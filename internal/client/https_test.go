package client

import "testing"

func TestValidateHTTPSPublicUIDev(t *testing.T) {
	cases := []struct {
		name string
		args []string
		ok   bool
	}{
		{"public-ui-dev alone", []string{"--public-ui-dev"}, false},
		{"public-ui-dev without ui-dev", []string{"--headless", "--domain", "dev.example.test", "--public-ui-dev"}, false},
		{"ui-dev with domain without public-ui-dev", []string{"--headless", "--domain", "dev.example.test", "--ui-dev", "http://127.0.0.1:5174"}, false},
		{"valid public-ui-dev", []string{"--headless", "--domain", "dev.example.test", "--ui-dev", "http://127.0.0.1:5174", "--public-ui-dev"}, true},
		{"valid public-ui-dev with mcp", []string{"--headless", "--domain", "dev.example.test", "--mcp", "--ui-dev", "http://127.0.0.1:5174", "--public-ui-dev"}, true},
	}
	for _, tc := range cases {
		a, err := parseArgs(tc.args, []string{"ui-dev", "port", "domain", "acme-email"}, []string{"take-over", "tcp-only", "headless", "mcp", "public-ui-dev"})
		if err != nil {
			t.Fatalf("%s: parseArgs failed: %v", tc.name, err)
		}
		err = validateHTTPSArgs(a)
		if tc.ok && err != nil {
			t.Errorf("%s: expected ok, got %v", tc.name, err)
		}
		if !tc.ok && err == nil {
			t.Errorf("%s: expected error, got nil", tc.name)
		}
	}
}
