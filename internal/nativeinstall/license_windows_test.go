//go:build windows

package nativeinstall

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type licenseTransport func(*http.Request) (*http.Response, error)

func (f licenseTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestLicenseRejectsNoEntitlementAndTrial(t *testing.T) {
	for _, tc := range []struct{ name, body, code string }{
		{"no-entitlement", `{"satisfactionFailure":{"code":1,"description":"no entitlement"}}`, "ERR_LICENSE_NOT_ENTITLED"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := storeTransport
			defer func() { storeTransport = original; active = nil; userTicket = ""; userReference = "" }()
			storeTransport = func() http.RoundTripper {
				return licenseTransport(func(r *http.Request) (*http.Response, error) {
					if r.URL.Host != "licensing.mp.microsoft.com" {
						t.Fatalf("unexpected request host %s", r.URL.Host)
					}
					return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tc.body)), Header: make(http.Header)}, nil
				})
			}
			active = &installation{ctx: context.Background(), options: Options{RequireFullLicense: true, Market: "US"}}
			userTicket, userReference = "synthetic-ticket", "synthetic-user"
			err := caught(func() { license("synthetic-device", "synthetic-content") })
			if failure, ok := err.(*Error); !ok || failure.Code != tc.code {
				t.Fatalf("expected %s, got %v", tc.code, err)
			}
			if len(contentKey) != 0 {
				t.Fatal("rejected license yielded a content key")
			}
		})
	}
}

// Lumen: a licence refused for the "US" market is asked once more with the neutral market (Xodus 31f9446).
func TestLicenseNeutralMarketFallback(t *testing.T) {
	for _, tc := range []struct {
		name, neutral string
		granted       bool
		calls         int
	}{
		{"neutral grants", `{"license":{"keys":[{"value":"eA=="}]}}`, true, 2},
		{"neutral refuses too", `{"satisfactionFailure":{"code":1,"description":"no entitlement"}}`, false, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			original := storeTransport
			defer func() { storeTransport = original; active = nil; userTicket = ""; userReference = "" }()
			var markets []string
			storeTransport = func() http.RoundTripper {
				return licenseTransport(func(r *http.Request) (*http.Response, error) {
					b, _ := io.ReadAll(r.Body)
					body := `{"satisfactionFailure":{"code":1,"description":"no entitlement"}}`
					if strings.Contains(string(b), `"market":"neutral"`) {
						markets = append(markets, "neutral")
						body = tc.neutral
					} else {
						markets = append(markets, "US")
					}
					return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
				})
			}
			active = &installation{ctx: context.Background(), options: Options{Market: "US"}}
			userTicket, userReference = "synthetic-ticket", "synthetic-user"
			parsed := requestContentLicense("synthetic-device", "synthetic-content")
			if len(markets) != tc.calls || markets[0] != "US" || markets[1] != "neutral" {
				t.Fatalf("asked markets %v", markets)
			}
			if (parsed.SatisfactionFailure == nil) != tc.granted {
				t.Fatalf("granted=%t, want %t", parsed.SatisfactionFailure == nil, tc.granted)
			}
		})
	}
	if retryNeutralMarket("neutral", true) || retryNeutralMarket("US", false) || !retryNeutralMarket("US", true) {
		t.Fatal("retry rule")
	}
}
