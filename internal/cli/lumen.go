// SPDX-License-Identifier: GPL-3.0-only
// Lumen Launcher addition (cmd/lumen-gdk): the Lumen launcher runs this
// command line as a hidden helper and reads it like a program, not a person.

package cli

import (
	"io"
	"os"
)

// machineProgress makes every Progress a progressMachine one.
var machineProgress bool

// LauncherMode prepares Run for a launcher window driving the command line:
//
//   - progress goes to stderr as one JSON line per update,
//     {"progress":{"phase":"...","done":n,"total":n}}, also with --json
//     (errors are already {"error":{...}} lines there with --json);
//   - when stdin is a pipe, its end stops the command like Ctrl-C: the
//     launcher's Cancel closes it, and so does the launcher going away.
func LauncherMode() {
	machineProgress = true
	prev := notifyInterrupt
	notifyInterrupt = func(ch chan<- os.Signal) func() {
		stop := prev(ch)
		if !isConsole(os.Stdin) {
			go func() {
				_, _ = io.Copy(io.Discard, os.Stdin)
				select {
				case ch <- os.Interrupt:
				default:
				}
			}()
		}
		return stop
	}
}
