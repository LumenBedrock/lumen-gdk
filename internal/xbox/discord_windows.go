//go:build windows

package xbox

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

const discordRelyingParty = "https://presence.lumenclient.net/"
const discordProofURL = "https://presence.lumenclient.net/xbox/windows-proof"

var errDiscordProof = errors.New("Discord account verification failed")

// LinkDiscord submits a proof for the explicitly selected account. The dedicated
// XSTS token never leaves this function except in the fixed HTTPS request.
func LinkDiscord(ctx context.Context, state, secret string) error {
	ctx = context.WithValue(ctx, noRedirectKey{}, true)
	if err := lockSession(ctx); err != nil {
		return errDiscordProof
	}
	defer func() { <-sessionGate }()
	if accountSelectionError != nil || preferredAccountID == "" {
		return errDiscordProof
	}
	if strings.HasPrefix(preferredAccountID, "browser:") {
		if selectedBrowser == nil || preferredAccountID != "browser:"+selectedBrowser.userID {
			return errDiscordProof
		}
	} else if selectedBrowser != nil {
		return errDiscordProof
	}
	s, err := ensureSessionLocked(ctx)
	if err != nil || s.accountID != preferredAccountID || s.userToken == "" || s.xuid == "" || s.uhs == "" {
		return errDiscordProof
	}
	dedicated, err := xblXSTSForParty(ctx, s.userToken, "", discordRelyingParty)
	if err != nil || dedicated.xuid != s.xuid || dedicated.uhs == "" {
		return errDiscordProof
	}
	body, _ := json.Marshal(struct {
		State  string `json:"state"`
		Secret string `json:"secret"`
	}{state, secret})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, discordProofURL, bytes.NewReader(body))
	if err != nil {
		return errDiscordProof
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", dedicated.authHeader())
	// Copy the client so redirects cannot forward the credential to another URL.
	client := *httpClient
	client.Timeout = 15 * time.Second
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		return errDiscordProof
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errDiscordProof
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4097))
	if err != nil || len(raw) > 4096 {
		return errDiscordProof
	}
	var result struct {
		Accepted bool `json:"accepted"`
	}
	if json.Unmarshal(raw, &result) != nil || !result.Accepted {
		return errDiscordProof
	}
	return nil
}
