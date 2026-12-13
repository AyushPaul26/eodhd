// Copyright (c) Paul Schick
// SPDX-License-Identifier: MIT

package eodhd

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/go-retryablehttp"
)

func TestClient_Do_BodyErrorKeepsResponse(t *testing.T) {
	cases := []struct {
		name       string
		format     string
		body       string
		truncate   bool
		wantPrefix string
	}{
		{name: "json", format: "json", body: `{"error":"bad"}`, wantPrefix: "eodhd: decode json response:"},
		{name: "csv", format: "csv", wantPrefix: "eodhd: decode csv response:"},
		{name: "read", format: "json", body: `[`, truncate: true, wantPrefix: "eodhd: read response:"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set(RateLimitHeader, "1000")
				w.Header().Set(RateLimitRemainingHeader, "3")
				w.Header().Set("X-Example-Request-Id", "synthetic-id")
				if tt.truncate {
					w.Header().Set("Content-Length", strconv.Itoa(len(tt.body)+10))
				}
				_, _ = io.WriteString(w, tt.body)
			}))
			defer srv.Close()

			c, err := NewClient("test-token")
			if err != nil {
				t.Fatal(err)
			}
			req, err := retryablehttp.NewRequest(http.MethodGet, srv.URL+"?fmt="+tt.format, nil)
			if err != nil {
				t.Fatal(err)
			}
			var out []*Ohlcv
			response, err := c.Do(req, &out)
			if err == nil {
				t.Fatal("expected a body error")
			}
			if response == nil {
				t.Fatal("HTTP response metadata was discarded")
			}
			if response.StatusCode != http.StatusOK || response.RateLimit != 1000 || response.RateLimitRemaining != 3 || response.Header.Get("X-Example-Request-Id") != "synthetic-id" {
				t.Fatal("unexpected response status or headers")
			}
			if !strings.HasPrefix(err.Error(), tt.wantPrefix) || errors.Unwrap(err) == nil {
				t.Fatalf("expected a wrapped error with context, got %v", err)
			}
			if tt.truncate && !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("expected wrapped io.ErrUnexpectedEOF, got %v", err)
			}
			var typeError *json.UnmarshalTypeError
			if tt.name == "json" && !errors.As(err, &typeError) {
				t.Fatalf("expected wrapped *json.UnmarshalTypeError, got %v", err)
			}
		})
	}
}
