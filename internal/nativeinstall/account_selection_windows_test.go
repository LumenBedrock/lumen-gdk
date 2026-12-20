//go:build windows

package nativeinstall

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/liteldev/LeviLauncher/internal/xbox"
)

func TestDefaultAccountDoesNotReplaceSavedSelection(t *testing.T) {
	dir := t.TempDir()
	if err := saveSharedAccount(dir, "first-account", "", "", true); err != nil {
		t.Fatal(err)
	}
	if err := saveSharedAccount(dir, "other-account", "", "", true); !errors.Is(err, xbox.ErrAccountChanged) {
		t.Fatalf("default account was allowed to replace a saved selection: %v", err)
	}
	var saved wamAccountSelection
	if err := loadProtected(filepath.Join(dir, "wam-account.dpapi"), &saved); err != nil || saved.AccountID != "first-account" {
		t.Fatalf("first account was not preserved: %v", err)
	}
}

func TestSharedAccountRestoresCurrentPreference(t *testing.T) {
	defer xbox.ConfigureAccountSelection("", nil)
	dir := t.TempDir()
	if e := saveProtected(filepath.Join(dir, "wam-account.dpapi"), wamAccountSelection{AccountID: "selected-account"}); e != nil {
		t.Fatal(e)
	}
	if e := RestoreSharedAccount(context.Background(), dir); e != nil {
		t.Fatal(e)
	}
}

func TestLegacyBrowserAccountRequiresNewSignIn(t *testing.T) {
	defer xbox.ConfigureAccountSelection("", nil)
	const account = "browser:legacy-account"
	dir := t.TempDir()
	if err := saveProtected(filepath.Join(dir, "wam-account.dpapi"), wamAccountSelection{AccountID: account}); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := RestoreSharedAccount(ctx, dir); err != nil {
		t.Fatal(err)
	}
	if id, err := xbox.GetAccountIDForUser(ctx, ""); err != nil || id != account {
		t.Fatalf("legacy browser account identity was lost: %v", err)
	}
	if _, err := xbox.GetAccountIDForUser(ctx, "123"); !errors.Is(err, xbox.ErrInteractionRequired) {
		t.Fatalf("legacy browser account did not request a new sign-in: %v", err)
	}
}

func TestSharedAccountRejectsCorruptPreference(t *testing.T) {
	defer xbox.ConfigureAccountSelection("", nil)
	dir := t.TempDir()
	p := filepath.Join(dir, "wam-account.dpapi")
	if e := os.WriteFile(p, []byte("corrupt selection"), 0600); e != nil {
		t.Fatal(e)
	}
	if RestoreSharedAccount(context.Background(), dir) == nil {
		t.Fatal("corrupt selection accepted")
	}
}
func TestSharedAccountFirstUseWithoutPreference(t *testing.T) {
	defer xbox.ConfigureAccountSelection("", nil)
	dir := t.TempDir()
	if e := RestoreSharedAccount(context.Background(), dir); e != nil {
		t.Fatal(e)
	}
	entries, e := os.ReadDir(dir)
	if e != nil {
		t.Fatal(e)
	}
	if len(entries) != 0 {
		t.Fatal("first use created an implicit account preference")
	}
}

func TestSavedAccountsSwitchAndSignOut(t *testing.T) {
	defer xbox.ConfigureAccountSelection("", nil)
	dir := t.TempDir()
	if err := saveSharedAccount(dir, "steve-id", "", "", false); err != nil {
		t.Fatal(err)
	}
	if err := ParkSharedAccount(dir, "Steve"); err != nil {
		t.Fatal(err)
	}
	if err := saveSharedAccount(dir, "browser:alex-id", "", "refresh-1", false); err != nil {
		t.Fatal(err)
	}
	if err := ParkSharedAccount(dir, "Alex"); err != nil {
		t.Fatal(err)
	}
	if got := SavedAccounts(dir); len(got) != 2 || got[0] != "Alex" || got[1] != "Steve" {
		t.Fatalf("saved accounts: %v", got)
	}
	// a rotated refresh token reaches the saved copy too
	if err := saveSharedAccount(dir, "browser:alex-id", "refresh-1", "refresh-2", false); err != nil {
		t.Fatal(err)
	}
	if err := SwitchSharedAccount(dir, "steve"); err != nil {
		t.Fatal(err)
	}
	var sel wamAccountSelection
	if err := loadProtected(filepath.Join(dir, "wam-account.dpapi"), &sel); err != nil || sel.AccountID != "steve-id" {
		t.Fatalf("switch did not select Steve: %v %q", err, sel.AccountID)
	}
	if err := SwitchSharedAccount(dir, "Alex"); err != nil {
		t.Fatal(err)
	}
	if err := loadProtected(filepath.Join(dir, "wam-account.dpapi"), &sel); err != nil || sel.BrowserRefresh != "refresh-2" {
		t.Fatalf("switch back lost the rotated token: %v %q", err, sel.BrowserRefresh)
	}
	if err := SwitchSharedAccount(dir, "Nobody"); AuthErrorCode(err) != "ERR_AUTH_ACCOUNT_UNKNOWN" {
		t.Fatalf("unknown account: %v", err)
	}
	if err := ForgetSharedAccount(dir); err != nil {
		t.Fatal(err)
	}
	if got := SavedAccounts(dir); len(got) != 1 || got[0] != "Steve" {
		t.Fatalf("sign-out must forget only Alex: %v", got)
	}
}
