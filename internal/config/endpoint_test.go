package config

import "testing"

func TestEndpoint(t *testing.T) {
	for _, tc := range []struct{ in, out string }{{"https://example.com/v1/", "https://example.com/v1/chat/completions"}, {"http://127.0.0.1:8080/v1", "http://127.0.0.1:8080/v1/chat/completions"}, {"https://example.com/prefix/chat/completions", "https://example.com/prefix/chat/completions"}} {
		got, e := endpoint(tc.in)
		if e != nil || got != tc.out {
			t.Fatalf("%s: %s %v", tc.in, got, e)
		}
	}
	for _, s := range []string{"http://example.com/v1", "https://key@example.com", "https://example.com?key=secret", "file:///tmp/a", "https://example.com/#x"} {
		if _, e := endpoint(s); e == nil {
			t.Fatalf("accepted %s", s)
		}
	}
}
func TestAPIEndpoints(t *testing.T) {
	for _, tc := range []struct{ api, suffix string }{{"openai-completions", "/chat/completions"}, {"openai-responses", "/responses"}, {"anthropic-messages", "/messages"}} {
		for _, base := range []string{"https://example.com/v1", "https://example.com/v1" + tc.suffix} {
			got, e := apiEndpoint(base, tc.api)
			if e != nil || got != "https://example.com/v1"+tc.suffix {
				t.Fatal(got, e)
			}
		}
	}
}
