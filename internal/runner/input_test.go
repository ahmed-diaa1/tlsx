package runner

import "testing"

func TestGetHostPortFromInput(t *testing.T) {
	cases := []struct {
		in, host, port string
	}{
		{"example.com", "example.com", ""},
		{" example.com ", "example.com", ""},
		{"example.com/login", "example.com", ""},
		{"example.com/login?next=1", "example.com", ""},
		{"example.com#top", "example.com", ""},
		{"https://example.com:8443/login", "example.com", "8443"},
		{"https://example.com", "example.com", ""},
		{"example.com:8443", "example.com", "8443"},
		{"http://", "", ""},
	}
	r := &Runner{}
	for _, c := range cases {
		host, port := r.getHostPortFromInput(c.in)
		if host != c.host || port != c.port {
			t.Errorf("getHostPortFromInput(%q) = (%q, %q), want (%q, %q)", c.in, host, port, c.host, c.port)
		}
	}
}
