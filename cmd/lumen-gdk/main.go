// SPDX-License-Identifier: GPL-3.0-only
// lumen-gdk: LeviLauncher's command line (internal/cli) without the launcher window, for the Lumen Launcher to drive.
// GPL-3.0-only like the code it wraps. The Lumen launcher sets LUMEN_GDK_LAUNCHER=1 (JSON progress, stdin end = cancel).
// Built from this package, it keeps all its files in %LOCALAPPDATA%\Lumen\gdk, apart from LeviLauncher's (apppath.LumenGDK).
package main

import (
	"fmt"
	"os"

	"github.com/liteldev/LeviLauncher/internal/apppath"
	"github.com/liteldev/LeviLauncher/internal/cli"
)

func main() {
	// A build that lost its build information would quietly use LeviLauncher's folders: refuse to run instead.
	if !apppath.LumenGDK() {
		fmt.Fprintln(os.Stderr, "lumen-gdk: this build cannot tell its own data folder (no Go build information); not starting")
		os.Exit(1)
	}
	// This command owns stdin. LauncherMode otherwise consumes it to watch
	// for cancellation, racing the JSON reader.
	linkDiscord := len(os.Args) >= 3 && os.Args[1] == "account" && os.Args[2] == "link-discord"
	if os.Getenv("LUMEN_GDK_LAUNCHER") == "1" && !linkDiscord {
		cli.LauncherMode()
	}
	os.Exit(cli.Run(os.Args[1:]))
}
