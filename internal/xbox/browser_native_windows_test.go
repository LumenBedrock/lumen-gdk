package xbox_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/liteldev/LeviLauncher/internal/nativeinstall"
	"github.com/liteldev/LeviLauncher/internal/xbox"
)

func TestBrowserAccountPersistsAcrossProcesses(t *testing.T) {
	const (
		phaseEnv = "LUMEN_TEST_BROWSER_ACCOUNT_PHASE"
		dirEnv   = "LUMEN_TEST_BROWSER_ACCOUNT_DIR"
		initial  = "test-initial-refresh"
		rotated  = "test-rotated-refresh"
		account  = "browser:test-user"
		xuid     = "123"
	)
	phase, dir := os.Getenv(phaseEnv), os.Getenv(dirEnv)
	if phase == "" {
		dir = t.TempDir()
		for _, next := range []string{"sign-in", "refresh", "refresh-and-sign-out", "signed-out"} {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestBrowserAccountPersistsAcrossProcesses$")
			cmd.Env = append(os.Environ(), phaseEnv+"="+next, dirEnv+"="+dir)
			output, err := cmd.CombinedOutput()
			cancel()
			if err != nil {
				t.Fatalf("%s: %v\n%s", next, err, output)
			}
			if next == "sign-in" || next == "refresh" {
				record, err := os.ReadFile(filepath.Join(dir, "wam-account.dpapi"))
				if err != nil {
					t.Fatal(err)
				}
				if bytes.Contains(record, []byte(initial)) || bytes.Contains(record, []byte(rotated)) {
					t.Fatal("refresh token was persisted in plaintext")
				}
			}
		}
		return
	}
	if dir == "" {
		t.Fatal("missing test account directory")
	}

	refreshes := 0
	xbox.MockBrowserHTTP(t, func(req *http.Request) (int, string) {
		if phase == "signed-out" {
			t.Fatal("a signed-out account sent a request")
		}
		var body string
		switch req.URL.Host + req.URL.Path {
		case "login.live.com/oauth20_connect.srf":
			if phase != "sign-in" {
				t.Fatal("account restoration started an interactive sign-in")
			}
			body = `{"user_code":"TEST-CODE","device_code":"private-device","verification_uri":"https://www.microsoft.com/link","expires_in":60}`
		case "login.live.com/oauth20_token.srf":
			if err := req.ParseForm(); err != nil {
				t.Fatal(err)
			}
			if phase == "sign-in" {
				if req.Form.Get("device_code") != "private-device" {
					t.Fatal("sign-in did not redeem the device code")
				}
				body = `{"access_token":"test-access","refresh_token":"` + initial + `","user_id":"test-user","expires_in":3600}`
				break
			}
			wanted := initial
			if phase == "refresh-and-sign-out" {
				wanted = rotated
			}
			if req.Form.Get("grant_type") != "refresh_token" || req.Form.Get("refresh_token") != wanted {
				t.Fatal("restart did not use the current saved refresh token")
			}
			refreshes++
			body = `{"access_token":"test-access","refresh_token":"` + rotated + `","user_id":"test-user","expires_in":3600}`
		case "user.auth.xboxlive.com/user/authenticate":
			body = `{"Token":"test-user-token"}`
		case "xsts.auth.xboxlive.com/xsts/authorize":
			body = `{"Token":"test-xsts","DisplayClaims":{"xui":[{"uhs":"test-hash","xid":"123","gtg":"Test"}]}}`
		default:
			t.Fatalf("unexpected request to %s", req.URL.Host)
		}
		return http.StatusOK, body
	})

	ctx := context.Background()
	if phase == "sign-in" {
		if err := nativeinstall.SignInBrowserAccount(ctx, dir, func(code xbox.BrowserSignInCode) {
			if code.UserCode != "TEST-CODE" {
				t.Fatal("missing browser sign-in challenge")
			}
		}); err != nil {
			t.Fatal(err)
		}
		return
	}
	if err := nativeinstall.RestoreSharedAccount(ctx, dir); err != nil {
		t.Fatal(err)
	}
	id, err := xbox.GetAccountIDForUser(ctx, xuid)
	if phase == "signed-out" {
		if _, statErr := os.Stat(filepath.Join(dir, "wam-account.dpapi")); !os.IsNotExist(statErr) {
			t.Fatalf("sign-out left a saved account record: %v", statErr)
		}
		if !errors.Is(err, xbox.ErrInteractionRequired) {
			t.Fatalf("sign-out did not survive restart: %v", err)
		}
		return
	}
	if err != nil || id != account || refreshes != 1 {
		t.Fatalf("browser account was not authenticated with one refresh: %v (refresh requests: %d)", err, refreshes)
	}
	if phase == "refresh-and-sign-out" {
		if err := nativeinstall.ForgetSharedAccount(dir); err != nil {
			t.Fatal(err)
		}
	}
}
