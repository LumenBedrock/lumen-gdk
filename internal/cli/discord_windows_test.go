//go:build windows

package cli

import (
	"strings"
	"testing"
)

func TestReadDiscordLinkRequest(t *testing.T) {
	state, secret := strings.Repeat("a", 32), strings.Repeat("b", 64)
	valid := `{"state":"` + state + `","secret":"` + secret + `"}`
	for _, tc := range []struct {
		input string
		valid bool
	}{
		{valid + "\n", true}, {valid, true},
		{`{"state":"` + strings.Repeat("A", 32) + `","secret":"` + secret + `"}`, false},
		{`{"state":"` + state + `","state":"` + state + `","secret":"` + secret + `"}`, false},
		{`{"state":"` + state + `","secret":"` + secret + `","extra":1}`, false},
		{valid + "{}", false}, {strings.Repeat(" ", 257) + valid, false}, {"{}", false},
	} {
		_, _, ok := readLinkRequest(strings.NewReader(tc.input))
		if ok != tc.valid {
			t.Fatal("unexpected request validation result")
		}
	}
}
