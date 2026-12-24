package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestGuard(t *testing.T) {
	browser := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != "localhost" || r.Header.Get("Origin") != "" || r.Header.Get("Cookie") != "" {
			t.Errorf("the browser got host %q and %v", r.Host, r.Header)
		}
	}))
	defer browser.Close()
	to, _ := url.Parse(browser.URL)
	for _, tc := range []struct {
		name, key, host, origin, cookie, path string
		want                                  int
	}{
		{name: "this machine", host: "localhost:6080", want: 200},
		{name: "its page", host: "127.0.0.1:6080", origin: "http://127.0.0.1:6080", want: 200},
		{name: "ipv6", host: "[::1]:6080", want: 200},
		{name: "another name", host: "evil.example:6080", want: 403},
		{name: "a name that starts alike", host: "localhost.evil.example", want: 403},
		{name: "the network, without a key", host: "192.0.2.1:6080", want: 403},
		{name: "another site", host: "localhost:6080", origin: "https://evil.example", want: 403},
		{name: "no key", key: "secret", host: "localhost:6080", want: 403},
		{name: "a wrong key", key: "secret", host: "192.0.2.1:6080", cookie: "other", want: 403},
		{name: "the key", key: "secret", host: "192.0.2.1:6080", cookie: "secret", want: 200},
		{name: "the key, from another site", key: "secret", host: "192.0.2.1:6080", cookie: "secret", origin: "https://evil.example", want: 403},
		{name: "the key in the address", key: "secret", host: "192.0.2.1:6080", path: "/?key=secret", want: 200},
		{name: "a wrong key in the address", key: "secret", host: "192.0.2.1:6080", path: "/?key=other", want: 403},
		{name: "the key in the address of the browser", key: "secret", host: "192.0.2.1:6080", path: "/json/list?key=secret", want: 403},
	} {
		if tc.path == "" {
			tc.path = "/json/list"
		}
		r := httptest.NewRequest(http.MethodGet, tc.path, nil)
		r.Host = tc.host
		if tc.origin != "" {
			r.Header.Set("Origin", tc.origin)
		}
		if tc.cookie != "" {
			r.AddCookie(&http.Cookie{Name: "screen", Value: tc.cookie})
		}
		w := httptest.NewRecorder()
		handler(to, tc.key).ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Errorf("%s: %d, want %d", tc.name, w.Code, tc.want)
		}
	}
}
