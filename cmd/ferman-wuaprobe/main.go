// Command ferman-wuaprobe is the phase F0 Windows Update API experiment.
//
// It runs one read-only Windows Update search through the WUA COM API and
// prints what it found. It never downloads or installs anything. See
// docs/deneyler/windows-update-api.md for how to run it and what to record.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/aspirin052/ferman/internal/version"
	"github.com/aspirin052/ferman/internal/wua"
)

func main() {
	criteria := flag.String("criteria", wua.DefaultCriteria, "WUA search criteria")
	offline := flag.Bool("offline", false, "search WUA's cached data only, without contacting the update source")
	jsonOut := flag.String("json", "", "also write the full report as JSON to this file")
	timeout := flag.Duration("timeout", 30*time.Minute, "give up if the search takes longer")
	flag.Parse()

	fmt.Println(version.String("ferman-wuaprobe"))
	fmt.Printf("criteria: %s\nonline:   %v\n\nsearching (read-only; this can take several minutes)...\n", *criteria, !*offline)

	type outcome struct {
		r   *wua.Report
		err error
	}
	done := make(chan outcome, 1)
	go func() {
		r, err := wua.Probe(wua.Options{Criteria: *criteria, Offline: *offline})
		done <- outcome{r, err}
	}()

	var o outcome
	select {
	case o = <-done:
	case <-time.After(*timeout):
		fmt.Fprintf(os.Stderr, "ferman-wuaprobe: search did not finish within %v\n", *timeout)
		os.Exit(3)
	}

	if o.r != nil {
		printReport(o.r)
		if *jsonOut != "" {
			if err := writeJSON(*jsonOut, o.r); err != nil {
				fmt.Fprintf(os.Stderr, "ferman-wuaprobe: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("\nreport written to %s\n", *jsonOut)
		}
	}
	if o.err != nil {
		fmt.Fprintf(os.Stderr, "ferman-wuaprobe: %v\n", o.err)
		os.Exit(1)
	}
}

func printReport(r *wua.Report) {
	fmt.Printf("\nhost:            %s (Windows %s)\n", r.Hostname, r.OSVersion)
	fmt.Printf("reboot pending:  %v\n", r.RebootRequired)
	for _, s := range r.Services {
		var flags []string
		if s.IsManaged {
			flags = append(flags, "WSUS/managed")
		}
		if s.IsDefaultAU {
			flags = append(flags, "default")
		}
		fmt.Printf("update service:  %s %s [%s]\n", s.Name, s.ServiceID, strings.Join(flags, ", "))
	}
	if r.SearchDuration > 0 {
		fmt.Printf("search:          %v, result %v\n", r.SearchDuration.Round(time.Millisecond), r.ResultCode)
	}

	s := r.Summarize()
	fmt.Printf("updates:         %d (may reboot: %d, already downloaded: %d, optional: %d)\n",
		s.Total, s.MayReboot, s.Downloaded, s.Optional)
	sevs := make([]string, 0, len(s.BySeverity))
	for k := range s.BySeverity {
		sevs = append(sevs, k)
	}
	sort.Strings(sevs)
	for _, k := range sevs {
		fmt.Printf("  %-12s %d\n", k, s.BySeverity[k])
	}

	if len(r.Updates) > 0 {
		fmt.Println()
	}
	for _, u := range r.Updates {
		kb := "-"
		if len(u.KBs) > 0 {
			kb = "KB" + strings.Join(u.KBs, ",KB")
		}
		sev := u.MsrcSeverity
		if sev == "" {
			sev = "-"
		}
		fmt.Printf("- %s\n    %s | %s | %s | %s\n", u.Title, kb, sev, u.RebootBehavior, strings.Join(u.Categories, ", "))
	}
	for _, w := range r.Warnings {
		fmt.Printf("warning: %s\n", w)
	}
}

func writeJSON(path string, r *wua.Report) error {
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}
