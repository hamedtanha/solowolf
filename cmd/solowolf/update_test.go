package main

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type fakeReleaseTransport func(*http.Request) (*http.Response, error)

func (f fakeReleaseTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestFetchReleaseBound(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
		ok     bool
	}{
		{200, "ok", true},
		{200, "oversized", false},
		{404, "no", false},
	} {
		c := &http.Client{Transport: fakeReleaseTransport(func(req *http.Request) (*http.Response, error) {
			if req.URL.String() != updateURL+"update-manifest.json" {
				t.Fatal(req.URL)
			}
			return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body)), Header: make(http.Header)}, nil
		})}
		if _, err := fetchRelease(c, "update-manifest.json", 4); (err == nil) != tc.ok {
			t.Fatal(tc, err)
		}
	}
}

func TestReleaseRedirect(t *testing.T) {
	client := releaseClient()
	for _, tc := range []struct {
		url string
		ok  bool
	}{
		{"https://release-assets.githubusercontent.com/file", true},
		{"http://github.com/file", false},
		{"https://github.com.evil.example/file", false},
		{"https://github.com:444/file", false},
		{"https://user@github.com/file", false},
	} {
		u, err := url.Parse(tc.url)
		if err != nil {
			t.Fatal(err)
		}
		if err := client.CheckRedirect(&http.Request{URL: u}, nil); (err == nil) != tc.ok {
			t.Fatal(tc, err)
		}
	}
}
