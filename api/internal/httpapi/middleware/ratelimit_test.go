package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientIPUsesForwardedForBehindPrivatePeer(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "10.0.0.5:41234"
	r.Header.Set("X-Forwarded-For", "203.0.113.9")
	if got := ClientIP(r); got != "203.0.113.9" {
		t.Fatalf("ip=%q", got)
	}
}

func TestClientIPUsesRightmostForwardedEntry(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "127.0.0.1:41234"
	r.Header.Set("X-Forwarded-For", "1.2.3.4, 198.51.100.7")
	if got := ClientIP(r); got != "198.51.100.7" {
		t.Fatalf("ip=%q", got)
	}
}

func TestClientIPIgnoresSpoofedHeaderFromPublicPeer(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "198.51.100.20:41234"
	r.Header.Set("X-Forwarded-For", "203.0.113.9")
	if got := ClientIP(r); got != "198.51.100.20" {
		t.Fatalf("ip=%q", got)
	}
}

func TestClientIPIgnoresMalformedForwardedEntry(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "172.17.0.2:41234"
	r.Header.Set("X-Forwarded-For", "unknown")
	if got := ClientIP(r); got != "172.17.0.2" {
		t.Fatalf("ip=%q", got)
	}
}

func TestClientIPWithoutPort(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "::1"
	if got := ClientIP(r); got != "::1" {
		t.Fatalf("ip=%q", got)
	}
}
