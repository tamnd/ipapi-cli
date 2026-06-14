package ipapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tamnd/ipapi-cli/ipapi"
)

const fakeSuccessJSON = `{"status":"success","country":"Australia","countryCode":"AU","region":"QLD","regionName":"Queensland","city":"South Brisbane","zip":"4101","lat":-27.4766,"lon":153.0166,"timezone":"Australia/Brisbane","isp":"Cloudflare","org":"Cloudflare","as":"AS13335 Cloudflare, Inc.","query":"1.1.1.1"}`

const fakeFailJSON = `{"status":"fail","message":"private range","query":"192.168.1.1"}`

func newTestClient(ts *httptest.Server) *ipapi.Client {
	cfg := ipapi.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return ipapi.NewClient(cfg)
}

func TestLookupSendsUA(t *testing.T) {
	var gotUA string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		_, _ = fmt.Fprint(w, fakeSuccessJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Lookup(context.Background(), "1.1.1.1")
	if err != nil {
		t.Fatal(err)
	}
	if gotUA == "" {
		t.Error("User-Agent not sent")
	}
}

func TestLookupParsesSuccess(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeSuccessJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	info, err := c.Lookup(context.Background(), "1.1.1.1")
	if err != nil {
		t.Fatal(err)
	}
	if info.Query != "1.1.1.1" {
		t.Errorf("info.Query = %q, want 1.1.1.1", info.Query)
	}
	if info.City != "South Brisbane" {
		t.Errorf("info.City = %q, want South Brisbane", info.City)
	}
	if info.Country != "Australia" {
		t.Errorf("info.Country = %q, want Australia", info.Country)
	}
	if info.CountryCode != "AU" {
		t.Errorf("info.CountryCode = %q, want AU", info.CountryCode)
	}
	if info.RegionName != "Queensland" {
		t.Errorf("info.RegionName = %q, want Queensland", info.RegionName)
	}
	if info.Lat != -27.4766 {
		t.Errorf("info.Lat = %v, want -27.4766", info.Lat)
	}
	if info.Lon != 153.0166 {
		t.Errorf("info.Lon = %v, want 153.0166", info.Lon)
	}
	if info.Status != "success" {
		t.Errorf("info.Status = %q, want success", info.Status)
	}
}

func TestLookupHandlesFailStatus(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeFailJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Lookup(context.Background(), "192.168.1.1")
	if err == nil {
		t.Fatal("expected error for fail status, got nil")
	}
	if !strings.Contains(err.Error(), "private range") {
		t.Errorf("error = %q, want to contain private range", err.Error())
	}
}

func TestLookupRetriesOn503(t *testing.T) {
	var hits int
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = fmt.Fprint(w, fakeSuccessJSON)
	}))
	defer ts.Close()

	cfg := ipapi.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	cfg.Retries = 3
	c := ipapi.NewClient(cfg)

	_, err := c.Lookup(context.Background(), "1.1.1.1")
	if err != nil {
		t.Fatal(err)
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
}

func TestLookupEmptyIPUsesOwnPath(t *testing.T) {
	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = fmt.Fprint(w, fakeSuccessJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Lookup(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if gotPath != "/json/" {
		t.Errorf("path = %q, want /json/", gotPath)
	}
}

func TestBatchParsesResults(t *testing.T) {
	const fakeBatchJSON = `[{"status":"success","country":"United States","countryCode":"US","region":"VA","regionName":"Virginia","city":"Ashburn","zip":"20149","lat":39.03,"lon":-77.5,"timezone":"America/New_York","isp":"Google LLC","org":"Google LLC","as":"AS15169 Google LLC","query":"8.8.8.8"},{"status":"success","country":"Australia","countryCode":"AU","region":"QLD","regionName":"Queensland","city":"South Brisbane","zip":"4101","lat":-27.4766,"lon":153.0166,"timezone":"Australia/Brisbane","isp":"Cloudflare","org":"Cloudflare","as":"AS13335 Cloudflare, Inc.","query":"1.1.1.1"}]`

	var gotMethod string
	var gotContentType string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotContentType = r.Header.Get("Content-Type")
		_, _ = fmt.Fprint(w, fakeBatchJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	results, err := c.Batch(context.Background(), []string{"8.8.8.8", "1.1.1.1"})
	if err != nil {
		t.Fatal(err)
	}
	if gotMethod != http.MethodPost {
		t.Errorf("method = %q, want POST", gotMethod)
	}
	if !strings.Contains(gotContentType, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", gotContentType)
	}
	if len(results) != 2 {
		t.Fatalf("len(results) = %d, want 2", len(results))
	}
	if results[0].Query != "8.8.8.8" {
		t.Errorf("results[0].Query = %q, want 8.8.8.8", results[0].Query)
	}
	if results[0].Country != "United States" {
		t.Errorf("results[0].Country = %q, want United States", results[0].Country)
	}
	if results[1].Query != "1.1.1.1" {
		t.Errorf("results[1].Query = %q, want 1.1.1.1", results[1].Query)
	}
	if results[1].CountryCode != "AU" {
		t.Errorf("results[1].CountryCode = %q, want AU", results[1].CountryCode)
	}
	if results[0].RegionName != "Virginia" {
		t.Errorf("results[0].RegionName = %q, want Virginia", results[0].RegionName)
	}
}

func TestBatchSendsCorrectPayload(t *testing.T) {
	var gotBody []map[string]string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = fmt.Fprint(w, `[{"status":"success","country":"US","countryCode":"US","query":"8.8.8.8"}]`)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	_, err := c.Batch(context.Background(), []string{"8.8.8.8"})
	if err != nil {
		t.Fatal(err)
	}
	if len(gotBody) != 1 || gotBody[0]["query"] != "8.8.8.8" {
		t.Errorf("batch payload = %v, want [{query:8.8.8.8}]", gotBody)
	}
}

func TestBatchHandlesFailEntry(t *testing.T) {
	const fakeMixedJSON = `[{"status":"success","country":"United States","countryCode":"US","query":"8.8.8.8"},{"status":"fail","message":"private range","query":"192.168.1.1"}]`

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, fakeMixedJSON)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	results, err := c.Batch(context.Background(), []string{"8.8.8.8", "192.168.1.1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 2 {
		t.Fatalf("len(results) = %d, want 2", len(results))
	}
	// a failed entry still carries the queried IP and has empty geolocation fields
	if results[1].Query != "192.168.1.1" {
		t.Errorf("results[1].Query = %q, want 192.168.1.1", results[1].Query)
	}
	if results[1].Country != "" {
		t.Errorf("results[1].Country = %q, want empty for failed lookup", results[1].Country)
	}
	if results[1].Status != "fail" {
		t.Errorf("results[1].Status = %q, want fail", results[1].Status)
	}
}

func TestDefaultConfigUsesHTTP(t *testing.T) {
	cfg := ipapi.DefaultConfig()
	if !strings.HasPrefix(cfg.BaseURL, "http://") {
		t.Errorf("BaseURL = %q, must start with http:// (not https://)", cfg.BaseURL)
	}
}
