// Copyright (c) Paul Schick
// SPDX-License-Identifier: MIT

package eodhd

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestBulkEodParams_BuildPath(t *testing.T) {
	uStr := "https://eodhd.com/api"
	baseURL, _ := url.Parse(uStr)
	p := NewBulkEodParams("test-token", GetPtrString("US"), GetFormatJson())
	u, err := p.BuildPath(baseURL)
	if err != nil {
		t.Error(err)
	}
	expected := "https://eodhd.com/api/eod-bulk-last-day/US?api_token=test-token&fmt=json"
	if expected != u {
		t.Errorf("expected %s, got %s", expected, u)
	}
}

func TestBulkEodService_GetBulkEod(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(RateLimitHeader, "1000")
		_, _ = w.Write([]byte(`[{"code":"AAPL","exchange_short_name":"US","date":"2024-01-02","open":100,"high":105,"low":99,"close":104,"adjusted_close":104,"volume":1000}]`))
	}))
	defer srv.Close()

	c, err := NewClient("test-token")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.setBaseUrl(srv.URL); err != nil {
		t.Fatal(err)
	}

	items, resp, err := c.BulkEodService.GetBulkEod(GetPtrString("US"), GetFormatJson())
	if err != nil {
		t.Fatal(err)
	}
	if resp == nil || len(items) != 1 || items[0].Code != "AAPL" {
		t.Fatalf("unexpected bulk eod result: %+v", items)
	}
}
