//go:build windows

package xbox

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type discordTransport func(*http.Request) (*http.Response, error)

func (f discordTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func discordResponse(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestDiscordProofSelectionAndTransport(t *testing.T) {
	old := httpClient
	t.Cleanup(func() { httpClient = old; ConfigureAccountSelection("", nil) })
	for _, tc := range []struct {
		name                 string
		selected, xuid, hash string
		status               int
		response             string
		wantOK               bool
	}{
		{"accepted", "chosen", "123", "hash", 200, `{"accepted":true}`, true},
		{"no selection", "", "123", "hash", 200, `{"accepted":true}`, false},
		{"other account", "other", "123", "hash", 200, `{"accepted":true}`, false},
		{"other xuid", "chosen", "456", "hash", 200, `{"accepted":true}`, false},
		{"different token hash", "chosen", "123", "other", 200, `{"accepted":true}`, true},
		{"redirect", "chosen", "123", "hash", 307, `{"accepted":true}`, false},
		{"not accepted", "chosen", "123", "hash", 200, `{"accepted":false}`, false},
		{"bad response", "chosen", "123", "hash", 200, `{"accepted":true}x`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ConfigureAccountSelection(tc.selected, nil)
			if tc.selected != "" {
				cached = &session{accountID: "chosen", xuid: "123", uhs: "hash", userToken: "user", xsts: "general", exp: time.Now().Add(time.Hour)}
			}
			var auth, proof, redirected int
			httpClient = &http.Client{Transport: discordTransport(func(r *http.Request) (*http.Response, error) {
				switch r.URL.String() {
				case "https://xsts.auth.xboxlive.com/xsts/authorize":
					auth++
					var b struct {
						RelyingParty string
						Properties   struct{ UserTokens []string }
					}
					if json.NewDecoder(r.Body).Decode(&b) != nil || b.RelyingParty != discordRelyingParty || len(b.Properties.UserTokens) != 1 || b.Properties.UserTokens[0] != "user" {
						t.Fatal("incorrect dedicated authorization")
					}
					return discordResponse(200, `{"Token":"dedicated","DisplayClaims":{"xui":[{"xid":"`+tc.xuid+`","uhs":"`+tc.hash+`"}]}}`), nil
				case discordProofURL:
					proof++
					var b map[string]string
					if r.Method != "POST" || r.Header.Get("Authorization") != "XBL3.0 x="+tc.hash+";dedicated" || r.Header.Get("Content-Type") != "application/json" || json.NewDecoder(r.Body).Decode(&b) != nil || len(b) != 2 || b["state"] != "state" || b["secret"] != "secret" {
						t.Fatal("incorrect proof request")
					}
					resp := discordResponse(tc.status, tc.response)
					resp.Header.Set("Location", "https://example.invalid/")
					return resp, nil
				default:
					redirected++
					return nil, context.Canceled
				}
			})}
			err := LinkDiscord(context.Background(), "state", "secret")
			if (err == nil) != tc.wantOK || redirected != 0 {
				t.Fatal("unexpected proof result or redirect")
			}
			if (tc.selected == "" || tc.selected == "other") && (auth != 0 || proof != 0) {
				t.Fatal("unselected account used")
			}
			if tc.xuid != "123" && proof != 0 {
				t.Fatal("mismatched identity used")
			}
		})
	}
}

func TestDiscordTokenRedirectAndBrowserSelection(t *testing.T) {
	old := httpClient
	t.Cleanup(func() { httpClient = old; ConfigureAccountSelection("", nil) })
	ConfigureAccountSelection("chosen", nil)
	cached = &session{accountID: "chosen", xuid: "123", uhs: "hash", userToken: "user", exp: time.Now().Add(time.Hour)}
	calls := 0
	httpClient = &http.Client{Transport: discordTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		resp := discordResponse(307, "")
		resp.Header.Set("Location", "https://example.invalid/")
		return resp, nil
	})}
	if LinkDiscord(context.Background(), "state", "secret") == nil || calls != 1 {
		t.Fatal("token redirect was followed")
	}
	ConfigureAccountSelection("browser:chosen", nil)
	cached = &session{accountID: "browser:chosen", xuid: "123", uhs: "hash", userToken: "user", exp: time.Now().Add(time.Hour)}
	if LinkDiscord(context.Background(), "state", "secret") == nil || calls != 1 {
		t.Fatal("missing browser selection used")
	}
}
