package types

import (
	"encoding/json"
	"testing"
)

func TestHoneypotStatus_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		in   string
		want HoneypotStatus
	}{
		{`true`, HoneypotStatusTrue},
		{`false`, HoneypotStatusFalse},
		{`"unknown"`, HoneypotStatusUnknown},
		{`null`, ""},
	}

	for _, tt := range tests {
		var got struct {
			IsHoneypot HoneypotStatus `json:"is_honeypot"`
		}
		if err := json.Unmarshal([]byte(`{"is_honeypot":`+tt.in+`}`), &got); err != nil {
			t.Fatalf("Unmarshal(%s) error = %v", tt.in, err)
		}
		if got.IsHoneypot != tt.want {
			t.Errorf("Unmarshal(%s) = %q, want %q", tt.in, got.IsHoneypot, tt.want)
		}
	}

	var h HoneypotStatus
	if err := json.Unmarshal([]byte(`1`), &h); err == nil {
		t.Error("Unmarshal(1) error = nil, want an error")
	}
}

func TestHoneypotStatus_MarshalJSON(t *testing.T) {
	tests := []struct {
		in   HoneypotStatus
		want string
	}{
		{HoneypotStatusTrue, `true`},
		{HoneypotStatusFalse, `false`},
		{HoneypotStatusUnknown, `"unknown"`},
		{"", `null`},
	}

	for _, tt := range tests {
		got, err := json.Marshal(tt.in)
		if err != nil {
			t.Fatalf("Marshal(%q) error = %v", tt.in, err)
		}
		if string(got) != tt.want {
			t.Errorf("Marshal(%q) = %s, want %s", tt.in, got, tt.want)
		}
	}
}

func TestHoldersCountPoint_JSON(t *testing.T) {
	var points []HoldersCountPoint
	if err := json.Unmarshal([]byte(`[["2026-04-28T00:00:00.000Z",52790],["2026-04-29T00:00:00.000Z",52865.0]]`), &points); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if len(points) != 2 || points[0].Count != 52790 || points[1].Count != 52865 || points[1].Timestamp != "2026-04-29T00:00:00.000Z" {
		t.Fatalf("Unmarshal() = %+v", points)
	}

	b, err := json.Marshal(points[0])
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	if string(b) != `["2026-04-28T00:00:00.000Z",52790]` {
		t.Errorf("Marshal() = %s", b)
	}

	var p HoldersCountPoint
	if err := json.Unmarshal([]byte(`["2026-04-28T00:00:00.000Z"]`), &p); err == nil {
		t.Error("Unmarshal() of a single element error = nil, want an error")
	}
}
