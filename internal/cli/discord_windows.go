//go:build windows

package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"time"

	"github.com/liteldev/LeviLauncher/internal/xbox"
)

func init() {
	Register(&Command{
		Path:        "account link-discord",
		Summary:     "verify the saved account for Discord linking",
		Description: "Reads one JSON line containing state and secret from standard input. Requires --json and a saved account. Never opens sign-in UI.",
		Examples:    []string{"account link-discord --json"},
		NoBootstrap: true,
		Run:         runLinkDiscord,
	})
}

func lowerHex(s string, size int) bool {
	if len(s) != size {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// Reject duplicate and unknown fields as well as trailing JSON.
func readLinkRequest(r io.Reader) (state, secret string, ok bool) {
	raw, err := bufio.NewReader(io.LimitReader(r, 257)).ReadBytes('\n')
	if (err != nil && err != io.EOF) || len(raw) > 256 {
		return "", "", false
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	t, err := d.Token()
	if err != nil || t != json.Delim('{') {
		return "", "", false
	}
	seen := map[string]bool{}
	for d.More() {
		key, err := d.Token()
		k, valid := key.(string)
		if err != nil || !valid || seen[k] || (k != "state" && k != "secret") {
			return "", "", false
		}
		seen[k] = true
		var v string
		if d.Decode(&v) != nil {
			return "", "", false
		}
		if k == "state" {
			state = v
		} else {
			secret = v
		}
	}
	t, err = d.Token()
	if err != nil || t != json.Delim('}') {
		return "", "", false
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return "", "", false
	}
	return state, secret, lowerHex(state, 32) && lowerHex(secret, 64)
}

func runLinkDiscord(c *Ctx) error {
	if !c.G.JSON {
		return UsageError("this command requires --json")
	}
	state, secret, ok := readLinkRequest(c.Stdin)
	if !ok {
		return UsageError("invalid Discord link request")
	}
	ctx, cancel := context.WithTimeout(c.Context(), 45*time.Second)
	defer cancel()
	if RestoreAccount(ctx) != nil || xbox.LinkDiscord(ctx, state, secret) != nil {
		return Errorf(ExitAuth, "ERR_DISCORD_LINK", "Discord account verification failed")
	}
	return json.NewEncoder(c.Stdout).Encode(struct {
		Accepted bool `json:"accepted"`
	}{true})
}
