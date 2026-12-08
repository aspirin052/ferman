// Package wua reads update state from the Windows Update Agent (WUA) COM API.
//
// This is the phase F0 experiment: it answers whether we can drive WUA from Go
// on Windows Server 2016–2025 and Windows 11, how long a search takes, and
// whether machines get updates from Microsoft or from WSUS. It is strictly
// read-only: it searches and reports, and never downloads, installs, hides or
// accepts anything, so it is safe on production servers. The search does
// contact the configured update source (Microsoft Update or WSUS).
//
// Phase F5 builds download and installation on top of this package.
package wua

import (
	"errors"
	"fmt"
	"time"
)

// DefaultCriteria finds applicable software updates that are not installed
// and not hidden; the same set the Windows Update settings page offers.
const DefaultCriteria = "IsInstalled=0 and IsHidden=0 and Type='Software'"

// ErrUnsupported is returned on platforms other than Windows.
var ErrUnsupported = errors.New("wua: Windows Update Agent is only available on Windows")

// Options control a Probe run.
type Options struct {
	// Criteria is the WUA search criteria string (default DefaultCriteria).
	Criteria string
	// Offline searches only WUA's cached data instead of contacting the
	// update source. Faster, but may be stale.
	Offline bool
}

// Report is everything one probe run learned about a machine.
type Report struct {
	Hostname       string        `json:"hostname"`
	OSVersion      string        `json:"os_version"` // e.g. 10.0.20348
	ProbeStarted   time.Time     `json:"probe_started"`
	Criteria       string        `json:"criteria"`
	Online         bool          `json:"online"`
	SearchDuration time.Duration `json:"search_duration_ns"`
	ResultCode     ResultCode    `json:"result_code"`
	RebootRequired bool          `json:"reboot_required"`
	Services       []Service     `json:"services"`
	Updates        []Update      `json:"updates"`
	// Warnings collects non-fatal problems, such as a property an older
	// Windows version does not expose.
	Warnings []string `json:"warnings,omitempty"`
}

// Service is an update source registered with WUA.
type Service struct {
	Name      string `json:"name"`
	ServiceID string `json:"service_id"`
	// IsManaged is true for a WSUS server configured through policy.
	IsManaged bool `json:"is_managed"`
	// IsDefaultAU is true for the source Automatic Updates uses.
	IsDefaultAU bool `json:"is_default_au"`
}

// Update is one applicable update found by the search.
type Update struct {
	Title          string         `json:"title"`
	UpdateID       string         `json:"update_id"`
	Revision       int            `json:"revision"`
	KBs            []string       `json:"kbs,omitempty"`
	Categories     []string       `json:"categories,omitempty"`
	MsrcSeverity   string         `json:"msrc_severity,omitempty"` // Critical, Important, ...
	IsDownloaded   bool           `json:"is_downloaded"`
	IsMandatory    bool           `json:"is_mandatory"`
	BrowseOnly     bool           `json:"browse_only"` // optional update
	RebootBehavior RebootBehavior `json:"reboot_behavior"`
	CanRequestUser bool           `json:"can_request_user_input"`
	LastChanged    time.Time      `json:"last_deployment_change,omitempty"`
}

// ResultCode mirrors WUA's OperationResultCode.
type ResultCode int

// OperationResultCode values.
const (
	ResultNotStarted          ResultCode = 0
	ResultInProgress          ResultCode = 1
	ResultSucceeded           ResultCode = 2
	ResultSucceededWithErrors ResultCode = 3
	ResultFailed              ResultCode = 4
	ResultAborted             ResultCode = 5
)

func (c ResultCode) String() string {
	switch c {
	case ResultNotStarted:
		return "NotStarted"
	case ResultInProgress:
		return "InProgress"
	case ResultSucceeded:
		return "Succeeded"
	case ResultSucceededWithErrors:
		return "SucceededWithErrors"
	case ResultFailed:
		return "Failed"
	case ResultAborted:
		return "Aborted"
	}
	return fmt.Sprintf("ResultCode(%d)", int(c))
}

// RebootBehavior mirrors WUA's InstallationRebootBehavior.
type RebootBehavior int

// InstallationRebootBehavior values.
const (
	RebootNever      RebootBehavior = 0
	RebootAlways     RebootBehavior = 1
	RebootCanRequest RebootBehavior = 2
)

func (b RebootBehavior) String() string {
	switch b {
	case RebootNever:
		return "NeverReboots"
	case RebootAlways:
		return "AlwaysRequiresReboot"
	case RebootCanRequest:
		return "CanRequestReboot"
	}
	return fmt.Sprintf("RebootBehavior(%d)", int(b))
}

// MayReboot reports whether installing the update may need a restart. For
// servers this decides whether it waits for a maintenance window.
func (b RebootBehavior) MayReboot() bool { return b != RebootNever }

// Summary counts updates by severity and reboot need.
type Summary struct {
	Total      int
	BySeverity map[string]int // "" is counted as "Unrated"
	MayReboot  int
	Downloaded int
	Optional   int
}

// Summarize counts the updates in a report.
func (r *Report) Summarize() Summary {
	s := Summary{BySeverity: map[string]int{}}
	for _, u := range r.Updates {
		s.Total++
		sev := u.MsrcSeverity
		if sev == "" {
			sev = "Unrated"
		}
		s.BySeverity[sev]++
		if u.RebootBehavior.MayReboot() {
			s.MayReboot++
		}
		if u.IsDownloaded {
			s.Downloaded++
		}
		if u.BrowseOnly {
			s.Optional++
		}
	}
	return s
}

func (o Options) criteria() string {
	if o.Criteria == "" {
		return DefaultCriteria
	}
	return o.Criteria
}
