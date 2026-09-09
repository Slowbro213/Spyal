package redirect_test

import (
	"testing"

	"spyal/pkg/utils/redirect"
)

func TestSafeKeepsInAppPaths(t *testing.T) {
	t.Parallel()

	cases := map[string]string{
		"/":                    "/",
		"/room/abc123":         "/room/abc123",
		"/games?q=spy":         "/games?q=spy",
		"/create/local":        "/create/local",
		"/room/abc?a=1&b=2":    "/room/abc?a=1&b=2",
		"/path%20with%20space": "/path%20with%20space",
	}

	for in, want := range cases {
		if got := redirect.Safe(in); got != want {
			t.Errorf("Safe(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSafeRejectsOffSiteTargets(t *testing.T) {
	t.Parallel()

	// Every one of these must collapse to "/". The scheme-relative forms are
	// the interesting ones: they pass a naive leading-slash check but send the
	// browser to another origin.
	hostile := []string{
		"//evil.com",
		"//evil.com/path",
		"///evil.com",
		`/\evil.com`,
		`\\evil.com`,
		`/\/evil.com`,
		"https://evil.com",
		"http://evil.com/room/x",
		"//user@evil.com",
		"javascript:alert(1)",
		"data:text/html,<script>alert(1)</script>",
		"mailto:a@b.c",
		"relative/no/leading/slash",
		"",
		"/\nLocation: https://evil.com",
		"/\rSet-Cookie: a=b",
		"//evil.com\t",
	}

	for _, in := range hostile {
		if got := redirect.Safe(in); got != "/" {
			t.Errorf("Safe(%q) = %q, want %q", in, got, "/")
		}
	}
}

func TestSafeIsIdempotent(t *testing.T) {
	t.Parallel()

	for _, in := range []string{"/room/x", "//evil.com", "/games?q=1"} {
		once := redirect.Safe(in)
		if twice := redirect.Safe(once); twice != once {
			t.Errorf("Safe(Safe(%q)) = %q, want %q", in, twice, once)
		}
	}
}
