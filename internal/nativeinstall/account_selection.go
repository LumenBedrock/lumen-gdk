package nativeinstall

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/liteldev/LeviLauncher/internal/xbox"
)

var selectionMu sync.Mutex
var selectionEpoch atomic.Uint64

// Identity and keys are committed together: selecting another account replaces
// the entire protected record, including all of the previous account's keys.
type wamAccountSelection struct {
	AccountID      string
	BrowserRefresh string             `json:",omitempty"`
	Revision       string             `json:",omitempty"`
	Keys           []cachedContentKey `json:",omitempty"`
}

// RestoreSharedAccount loads the selected account and its protected browser refresh token.
func RestoreSharedAccount(ctx context.Context, dir string) error {
	return xbox.RestoreAccountSelection(ctx, func() (id, refresh string, err error) {
		selectionMu.Lock()
		defer selectionMu.Unlock()
		defer recoverFailure(&err)
		var saved struct{ AccountID, BrowserRefresh string }
		if e := loadProtected(filepath.Join(dir, "wam-account.dpapi"), &saved); e == nil {
			if saved.AccountID == "" || len(saved.AccountID) > 128 {
				failCode("ERR_AUTH_ACCOUNT_SELECTION", "invalid saved account identity")
			}
			return saved.AccountID, saved.BrowserRefresh, nil
		} else if !os.IsNotExist(e) {
			failCode("ERR_AUTH_ACCOUNT_SELECTION", "cannot restore saved account identity")
		}
		return "", "", nil
	}, browserRefreshSaver(dir))
}

func SignInSharedAccount(ctx context.Context, dir string, hwnd uintptr, dispatch func(func())) error {
	return xbox.SignIn(ctx, hwnd, func(id string) (err error) {
		return saveSharedAccountSelection(dir, id, "", "")
	}, dispatch)
}

// SignInDefaultSharedAccount uses Windows' silent account selection for a new session.
func SignInDefaultSharedAccount(ctx context.Context, dir string) error {
	return xbox.SignInDefault(ctx, func(id string) error {
		return saveSharedAccount(dir, id, "", "", true)
	})
}

// ForgetSharedAccount signs the launcher out: it deletes the saved account
// selection together with the content keys cached for it, and drops the
// in-memory Xbox session so nothing falls back to the old account. Signing
// out when no account is saved is not an error. The Microsoft account itself
// stays known to Windows.
func ForgetSharedAccount(dir string) (err error) {
	if dir == "" {
		return errors.New("invalid account directory")
	}
	return xbox.ForgetAccountSelection(func() (err error) {
		selectionMu.Lock()
		defer selectionMu.Unlock()
		defer recoverFailure(&err)
		if _, statErr := os.Stat(dir); os.IsNotExist(statErr) {
			return nil
		}
		lock := lockAccountSelection(dir)
		defer closeCacheLock(lock)
		var current wamAccountSelection // Lumen change: sign-out also forgets this account's saved copy
		if loadProtected(filepath.Join(dir, "wam-account.dpapi"), &current) == nil && current.AccountID != "" {
			_ = os.Remove(parkedPath(dir, current.AccountID))
		}
		clearCachedKeys(current.Keys)
		if e := os.Remove(filepath.Join(dir, "wam-account.dpapi")); e != nil && !os.IsNotExist(e) {
			return &Error{Code: "ERR_AUTH_ACCOUNT_SELECTION", Reason: "cannot remove saved account", cause: e}
		}
		selectionEpoch.Add(1)
		return nil
	})
}

func SignInBrowserAccount(ctx context.Context, dir string, notify func(xbox.BrowserSignInCode)) error {
	return xbox.SignInBrowser(ctx, notify, browserRefreshSaver(dir))
}

func browserRefreshSaver(dir string) xbox.BrowserRefreshSaver {
	return func(id, previous, next string) error {
		return saveSharedAccountSelection(dir, id, previous, next)
	}
}

func saveSharedAccountSelection(dir, id, previousRefresh, refresh string) error {
	return saveSharedAccount(dir, id, previousRefresh, refresh, false)
}

func saveSharedAccount(dir, id, previousRefresh, refresh string, onlyIfMissing bool) (err error) {
	selectionMu.Lock()
	defer selectionMu.Unlock()
	defer recoverFailure(&err)
	if id == "" || len(id) > 128 {
		failCode("ERR_AUTH_ACCOUNT_SELECTION", "invalid selected account identity")
	}
	secureCache(dir)
	lock := lockAccountSelection(dir)
	defer closeCacheLock(lock)
	path := filepath.Join(dir, "wam-account.dpapi")
	var saved wamAccountSelection
	loadErr := loadProtected(path, &saved)
	defer func() { clearCachedKeys(saved.Keys) }()
	if onlyIfMissing && !os.IsNotExist(loadErr) {
		return xbox.ErrAccountChanged
	}
	if previousRefresh != "" && (loadErr != nil || saved.AccountID != id || saved.BrowserRefresh != previousRefresh) {
		return xbox.ErrAccountChanged
	}
	changed := loadErr != nil || saved.AccountID != id || saved.Revision == ""
	if loadErr != nil || saved.AccountID != id {
		clearCachedKeys(saved.Keys)
		saved = wamAccountSelection{AccountID: id}
	}
	if changed {
		saved.Revision = rand.Text()
	}
	saved.BrowserRefresh = refresh
	if e := saveProtected(path, saved); e != nil {
		return &Error{Code: "ERR_AUTH_ACCOUNT_SELECTION", Reason: "cannot save selected account", cause: e}
	}
	var parked parkedAccount // Lumen change: a rotated browser refresh token also reaches the saved copy
	if loadProtected(parkedPath(dir, id), &parked) == nil && parked.BrowserRefresh != refresh {
		parked.BrowserRefresh = refresh
		_ = saveProtected(parkedPath(dir, id), parked)
	}
	if changed {
		selectionEpoch.Add(1)
	}
	return nil
}

// Lumen change: several saved accounts, switched from the launcher as on
// Linux. Each account that was signed in keeps a protected copy of its
// selection (account id, browser refresh token, gamertag; never content keys)
// under saved-accounts/. Switching makes one of them the selection again;
// the content keys of the account that was selected are dropped as before.
type parkedAccount struct {
	AccountID      string
	BrowserRefresh string `json:",omitempty"`
	Gamertag       string
}

func parkedPath(dir, id string) string {
	h := sha256.Sum256([]byte(id))
	return filepath.Join(dir, "saved-accounts", hex.EncodeToString(h[:12])+".dpapi")
}

// ParkSharedAccount keeps a copy of the selected account under its gamertag.
// No selection (signed out) is not an error.
func ParkSharedAccount(dir, gamertag string) (err error) {
	gamertag = strings.TrimSpace(gamertag)
	if gamertag == "" {
		return nil
	}
	selectionMu.Lock()
	defer selectionMu.Unlock()
	defer recoverFailure(&err)
	lock := lockAccountSelection(dir)
	defer closeCacheLock(lock)
	var saved wamAccountSelection
	e := loadProtected(filepath.Join(dir, "wam-account.dpapi"), &saved)
	clearCachedKeys(saved.Keys)
	if e != nil || saved.AccountID == "" {
		return nil
	}
	secureCache(filepath.Join(dir, "saved-accounts"))
	return saveProtected(parkedPath(dir, saved.AccountID), parkedAccount{saved.AccountID, saved.BrowserRefresh, gamertag})
}

func loadParked(dir string) []parkedAccount {
	files, _ := filepath.Glob(filepath.Join(dir, "saved-accounts", "*.dpapi"))
	var out []parkedAccount
	for _, f := range files {
		var p parkedAccount
		if loadProtected(f, &p) == nil && p.AccountID != "" && p.Gamertag != "" {
			out = append(out, p)
		}
	}
	return out
}

// SavedAccounts lists the gamertags of every saved account, sorted.
func SavedAccounts(dir string) []string {
	selectionMu.Lock()
	defer selectionMu.Unlock()
	names := []string{}
	for _, p := range loadParked(dir) {
		names = append(names, p.Gamertag)
	}
	sort.Strings(names)
	return names
}

// SwitchSharedAccount makes the saved account with this gamertag the selection.
func SwitchSharedAccount(dir, gamertag string) error {
	selectionMu.Lock()
	var found *parkedAccount
	for _, p := range loadParked(dir) {
		if strings.EqualFold(p.Gamertag, strings.TrimSpace(gamertag)) {
			found = &p
			break
		}
	}
	selectionMu.Unlock()
	if found == nil {
		return &Error{Code: "ERR_AUTH_ACCOUNT_UNKNOWN", Reason: "no saved account with this name"}
	}
	return saveSharedAccount(dir, found.AccountID, "", found.BrowserRefresh, false)
}
