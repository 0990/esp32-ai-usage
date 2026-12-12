package main

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAntigravityBuildsFramesFromCachedModelGroups(t *testing.T) {
	raw := []byte(`{"status":"SUCCESS","command":{"data":{"groups":[
		{"name":"Gemini Models","buckets":[
			{"id":"gemini-weekly","window":"weekly","remaining_fraction":0.1495,"reset_time":"2026-12-14T03:33:02Z"},
			{"id":"gemini-5h","window":"5h","remaining_fraction":1}]},
		{"name":"Claude and GPT models","buckets":[
			{"id":"3p-weekly","window":"weekly","remaining_fraction":0},
			{"id":"3p-5h","window":"5h"}]}
	]}}}`)
	groups, err := parseAntigravityUsage(raw)
	if err != nil {
		t.Fatal(err)
	}
	cfg := defaultConfig()
	cfg.Provider = "antigravity"
	path := filepath.Join(t.TempDir(), "config.json")
	e := NewEngine(cfg, path)
	e.antigravity = groups
	e.antigravityAt = time.Now().Add(-time.Hour)
	e.saveCache()

	restarted := NewEngine(cfg, path)
	restarted.loadCache()
	frames := restarted.buildFrames()
	if len(frames) != 2 {
		t.Fatalf("expected two model group frames, got %+v", frames)
	}
	gemini, claudeGPT := frames[0], frames[1]
	if gemini.Source != "Antigravity · Gemini" || gemini.Icon != "agy-g" || !gemini.Old ||
		gemini.P1 != 100 || gemini.P2 != 15 || gemini.S2 != fmtReset("2026-12-14T03:33:02Z", "wk") {
		t.Fatalf("incorrect Gemini frame: %+v", gemini)
	}
	if claudeGPT.Source != "Antigravity · Claude/GPT" || claudeGPT.Icon != "agy-c" ||
		claudeGPT.P1 != -1 || claudeGPT.P2 != 0 || claudeGPT.S1 != "--" {
		t.Fatalf("incorrect Claude/GPT frame: %+v", claudeGPT)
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
	if len(frames) == 0 {
		t.Fatal("no frames for Antigravity")
	}
	for i, want := range frames {
		e.renderCurrent(i != 0)
		var sent Frame
		if err := json.Unmarshal(<-e.writeCh, &sent); err != nil {
			t.Fatal(err)
		}
		if sent.Kind != "pct" || sent.Icon != want.Icon || sent.P1 != want.P1 || sent.P2 != want.P2 ||
			(sent.P1 < 0 && sent.P2 < 0) {
			t.Fatalf("invalid serial frame: %+v", sent)
		}
	}
}
