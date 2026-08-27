package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRunMetricText(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"--kg", "70", "--cm", "175"}, &out); err != nil {
		t.Fatal(err)
	}
	want := "BMI: 22.86\nCategory: Normal\n"
	if out.String() != want {
		t.Fatalf("got %q, want %q", out.String(), want)
	}
}

func TestRunJSON(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"--lb", "154", "--in", "69", "--json"}, &out); err != nil {
		t.Fatal(err)
	}
	var report Report
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if report.Category != "Normal" || report.System != "imperial" {
		t.Fatalf("unexpected report: %+v", report)
	}
}

func TestRunRejectsMixedUnits(t *testing.T) {
	var out bytes.Buffer
	err := run([]string{"--kg", "70", "--in", "69"}, &out)
	if err == nil || !strings.Contains(err.Error(), "either metric") {
		t.Fatalf("unexpected error: %v", err)
	}
}
