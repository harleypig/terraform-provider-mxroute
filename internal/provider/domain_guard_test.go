package provider

import "testing"

func TestTestDomainAllowed(t *testing.T) {
	t.Parallel()

	cases := []struct {
		domain string
		want   bool
	}{
		// Ephemeral e2e names in the maintainer's zone.
		{"e2e-20261120153000-a1b2.harleydev.com", true},
		{"mail.e2e-run1.harleydev.com", true},

		// A contributor's own throwaway domain.
		{"example.com", true},
		{"e2e-run1.harleydev.com.example.org", true},

		// Live names, however they are spelled.
		{"harleypig.com", false},
		{"harleypig.dev", false},
		{"harleydev.com", false},
		{"www.harleydev.com", false},
		{"mail.harleypig.com", false},
		{"HarleyPig.com", false},
		{"harleypig.dev.", false},
		{"E2E-run1.harleydev.com", false},
		{"e2e-run1.harleydev.com.", false},
		{"e2e-.harleydev.com", false},
		{"e2e-run1-.harleydev.com", false},
		{"note2e-run1.harleydev.com", false},
	}

	for _, tc := range cases {
		if got := testDomainAllowed(tc.domain); got != tc.want {
			t.Errorf("testDomainAllowed(%q) = %v, want %v", tc.domain, got, tc.want)
		}
	}

}
