//go:build windows

package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/liteldev/LeviLauncher/internal/apppath"
	"github.com/liteldev/LeviLauncher/internal/nativeinstall"
	"github.com/liteldev/LeviLauncher/internal/winhost"
	"github.com/liteldev/LeviLauncher/internal/xbox"
)

// SignIn shows the Microsoft account picker and saves the chosen account as
// the launcher's account, as the window's Sign in button does. The picker is
// owned by a native window of this process (winhost), so no Wails window is
// needed. Errors: ERR_NO_INTERACTIVE_DESKTOP (exit 8) in a service or other
// non-interactive session, ERR_CANCELED (exit 10) when the user closes the
// picker, ERR_AUTH_* (exit 5) otherwise.
//
// Lumen change: LUMEN_GDK_SIGNIN=browser uses the browser device-code sign-in
// of the other platforms instead (for PCs whose account picker closes at
// once); the account is then a "browser:" account, as on Linux.
func SignIn(ctx context.Context) error {
	if apppath.LumenGDK() && os.Getenv("LUMEN_GDK_SIGNIN") == "browser" {
		return signInBrowser(ctx)
	}
	if !winhost.InteractiveDesktop() {
		return Backend("ERR_NO_INTERACTIVE_DESKTOP")
	}
	title := "LeviLauncher sign-in"
	if apppath.LumenGDK() { // Lumen change: the player signs in for Lumen
		title = "Lumen sign-in"
	}
	host, err := winhost.New(winhost.Options{Title: title})
	if err != nil {
		return Errorf(ExitFailure, "ERR_AUTH_FAILED", "cannot open the sign-in window: %v", err)
	}
	defer host.Close()
	// A broken saved selection must not block choosing a new account.
	_ = RestoreAccount(ctx)
	if err := nativeinstall.SignInSharedAccount(ctx, apppath.AccountsDir(), host.HWND(), host.Dispatch); err != nil {
		return Backend(nativeinstall.AuthErrorCode(err)).WithDetail(err.Error())
	}
	return nil
}

// signInBrowser is account_unix.go's SignIn for Windows: the code goes to the
// caller as a notice and the page opens in the default browser.
func signInBrowser(ctx context.Context) error {
	_ = RestoreAccount(ctx)
	err := nativeinstall.SignInBrowserAccount(ctx, apppath.AccountsDir(), func(code xbox.BrowserSignInCode) {
		// always on stderr, also with --json (Notice is silent there): the launcher shows this line to the player
		fmt.Fprintf(os.Stderr, "Open %s and enter code %s\n", code.VerificationURL, code.UserCode)
		if strings.HasPrefix(code.VerificationURL, "https://") {
			_ = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", code.VerificationURL).Start()
		}
	})
	if err != nil {
		return Backend(nativeinstall.AuthErrorCode(err)).WithDetail(err.Error())
	}
	return nil
}
