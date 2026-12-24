// Screen lets a person see and drive the browser from a web page. The page
// speaks the DevTools protocol itself: this is the guard in front of it.
package main

import (
	"crypto/subtle"
	_ "embed"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"
)

//go:embed screen.html
var page []byte

func main() {
	browser := &url.URL{Scheme: "http", Host: os.Args[1]}
	s := &http.Server{Addr: os.Getenv("SCREEN_ADDR"), Handler: handler(browser, os.Getenv("SCREEN_KEY")), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(s.ListenAndServe())
}

func handler(browser *url.URL, key string) http.Handler {
	proxy := &httputil.ReverseProxy{Rewrite: func(r *httputil.ProxyRequest) {
		r.SetURL(browser)
		// The browser only answers to this name, and to no web page.
		r.Out.Host = "localhost"
		r.Out.Header.Del("Origin")
		r.Out.Header.Del("Cookie")
	}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; img-src data: blob:; frame-ancestors 'none'")
		w.Write(page)
	})
	mux.Handle("/json/", proxy)
	mux.Handle("GET /devtools/", proxy)
	return guard(key, mux)
}

// guard only lets in the person who has the key or, without one, whoever is on
// this machine. Neither lets in a page of another site.
func guard(key string, next http.Handler) http.Handler {
	same := func(s string) bool { return subtle.ConstantTimeCompare([]byte(s), []byte(key)) == 1 }
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" {
			if u, err := url.Parse(origin); err != nil || u.Host != r.Host {
				http.Error(w, "from another site", http.StatusForbidden)
				return
			}
		}
		if key == "" {
			if !local(r.Host) {
				http.Error(w, "open it as localhost, or set SCREEN_KEY", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
			return
		}
		if r.Method == http.MethodGet && r.URL.Path == "/" && same(r.URL.Query().Get("key")) {
			http.SetCookie(w, &http.Cookie{Name: "screen", Value: key, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 30 * 24 * 3600})
			// A page of its own, because a strict cookie does not follow a link.
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Referrer-Policy", "no-referrer")
			w.Write([]byte(`<!doctype html><meta http-equiv="refresh" content="0;url=/">`))
			return
		}
		if c, err := r.Cookie("screen"); err != nil || !same(c.Value) {
			http.Error(w, "open it with ?key=", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// local tells a name of this machine, which no other site can take.
func local(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return host == "localhost" || ip != nil && ip.IsLoopback()
}
