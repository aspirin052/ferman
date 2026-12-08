package wua

import (
	"encoding/json"
	"runtime"
	"testing"
)

func TestResultCodeString(t *testing.T) {
	cases := map[ResultCode]string{
		ResultSucceeded:           "Succeeded",
		ResultSucceededWithErrors: "SucceededWithErrors",
		ResultFailed:              "Failed",
		ResultCode(42):            "ResultCode(42)",
	}
	for c, want := range cases {
		if got := c.String(); got != want {
			t.Errorf("%d: got %q, want %q", int(c), got, want)
		}
	}
}

func TestRebootBehavior(t *testing.T) {
	if RebootNever.MayReboot() {
		t.Error("NeverReboots may reboot")
	}
	for _, b := range []RebootBehavior{RebootAlways, RebootCanRequest, RebootBehavior(9)} {
		if !b.MayReboot() {
			t.Errorf("%v: MayReboot false; unknown values must count as rebooting", b)
		}
	}
	if got := RebootCanRequest.String(); got != "CanRequestReboot" {
		t.Errorf("String = %q", got)
	}
}

func TestSummarize(t *testing.T) {
	r := &Report{Updates: []Update{
		{MsrcSeverity: "Critical", RebootBehavior: RebootCanRequest, IsDownloaded: true},
		{MsrcSeverity: "Critical", RebootBehavior: RebootNever},
		{RebootBehavior: RebootAlways, BrowseOnly: true},
	}}
	s := r.Summarize()
	if s.Total != 3 || s.MayReboot != 2 || s.Downloaded != 1 || s.Optional != 1 {
		t.Fatalf("unexpected summary: %+v", s)
	}
	if s.BySeverity["Critical"] != 2 || s.BySeverity["Unrated"] != 1 {
		t.Fatalf("unexpected severity counts: %v", s.BySeverity)
	}
}

func TestReportJSON(t *testing.T) {
	r := Report{Criteria: DefaultCriteria, Updates: []Update{{Title: "x", KBs: []string{"5034439"}}}}
	b, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var back Report
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if back.Updates[0].KBs[0] != "5034439" || back.Criteria != DefaultCriteria {
		t.Fatalf("round trip lost data: %+v", back)
	}
}

func TestOptionsDefaultCriteria(t *testing.T) {
	if got := (Options{}).criteria(); got != DefaultCriteria {
		t.Fatalf("criteria = %q", got)
	}
	if got := (Options{Criteria: "IsInstalled=1"}).criteria(); got != "IsInstalled=1" {
		t.Fatalf("criteria = %q", got)
	}
}

func TestProbeUnsupportedOffWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Probe contacts Windows Update; run cmd/ferman-wuaprobe by hand instead")
	}
	if _, err := Probe(Options{}); err != ErrUnsupported {
		t.Fatalf("err = %v, want ErrUnsupported", err)
	}
}
