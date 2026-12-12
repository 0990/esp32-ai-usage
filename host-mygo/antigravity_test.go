package main

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"testing"
)

func TestAntigravityParsesOnlyGeminiQuota(t *testing.T) {
	raw := []byte(`{"status":"SUCCESS","command":{"data":{"groups":[
		{"name":"Gemini Models","buckets":[
			{"id":"gemini-weekly","window":"weekly","remaining_fraction":0,"reset_time":"2026-12-14T03:33:02Z"},
			{"id":"gemini-5h","window":"5h"}]},
		{"name":"Claude and GPT models","buckets":[
			{"id":"3p-weekly","window":"weekly","remaining_fraction":0.9},
			{"id":"3p-5h","window":"5h","remaining_fraction":1}]}
	]}}}`)
	quota, err := parseAntigravityUsage(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !quota.OK || quota.H5.Left != -1 || quota.Wk.Left != 0 ||
		quota.Wk.Reset != fmtReset("2026-12-14T03:33:02Z", "wk") {
		t.Fatalf("incorrect Gemini quota: %+v", quota)
	}
}

func TestAntigravityLoadsOnlyGeminiFromLegacyCache(t *testing.T) {
	cfg := defaultConfig()
	cfg.Provider = "antigravity"
	path := filepath.Join(t.TempDir(), "config.json")
	raw := []byte(`{
		"Antigravity": [
			{"Name":"Claude and GPT models","Icon":"agy-c","Quota":{"h5":{"left":37},"wk":{"left":82},"ok":true}},
			{"Name":"Gemini Models","Icon":"agy-g","Quota":{"h5":{"left":100},"wk":{"left":15,"reset":"12-14 11:33"},"ok":true}}
		],
		"AntigravityAt": "2000-01-01T00:00:00Z"
	}`)
	if err := os.WriteFile(cachePath(path), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	e := NewEngine(cfg, path)
	e.loadCache()
	frames := e.buildFrames()
	if len(frames) != 1 {
		t.Fatalf("expected exactly one Gemini frame, got %+v", frames)
	}
	gemini := frames[0]
	if gemini.Source != "Antigravity · Gemini" || gemini.Icon != "agy-g" || !gemini.Old ||
		gemini.P1 != 100 || gemini.P2 != 15 || gemini.S2 != "12-14 11:33" {
		t.Fatalf("incorrect Gemini frame: %+v", gemini)
	}

	e.saveCache()
	raw, err := os.ReadFile(cachePath(path))
	if err != nil {
		t.Fatal(err)
	}
	var saved dataCache
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	if len(saved.Antigravity) != 1 || saved.Antigravity[0].Icon != "agy-g" || saved.Antigravity[0].Quota.Wk.Left != 15 {
		t.Fatalf("expected only Gemini in the saved cache, got %+v", saved.Antigravity)
	}
}

func TestAntigravityLive(t *testing.T) {
	if os.Getenv("ESP32_ANTIGRAVITY_LIVE_TEST") != "1" {
		t.Skip("set ESP32_ANTIGRAVITY_LIVE_TEST=1 to query the logged-in local CLI")
	}
	cfg := defaultConfig()
	cfg.Provider = "antigravity"
	e := NewEngine(cfg, filepath.Join(t.TempDir(), "config.json"))
	e.ctx = t.Context()
	e.OnLog = func(entry LogEntry) { t.Log(entry.Msg) }
	if !e.fetchOnce(e.ctx, e.client, cfg) {
		t.Fatal("Antigravity quota query failed")
	}
	frames := e.buildFrames()
	if len(frames) != 1 || frames[0].Source != "Antigravity · Gemini" {
		t.Fatalf("expected exactly one Gemini frame, got %+v", frames)
	}
	want := frames[0]
	e.renderCurrent(false)
	var sent Frame
	if err := json.Unmarshal(<-e.writeCh, &sent); err != nil {
		t.Fatal(err)
	}
	if sent.Kind != "pct" || sent.Icon != "agy-g" || sent.P1 != want.P1 || sent.P2 != want.P2 ||
		(sent.P1 < 0 && sent.P2 < 0) {
		t.Fatalf("invalid Gemini serial frame: %+v", sent)
	}
}
