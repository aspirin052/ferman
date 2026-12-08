// Command ferman-agent runs on managed endpoints (Windows and Linux).
//
// At this stage it only reports its version. Enrollment, the mTLS connection
// to the server and the service wrappers (Windows service, systemd unit) are
// added in phase F1.
package main

import (
	"flag"
	"fmt"

	"github.com/aspirin052/ferman/internal/version"
)

func main() {
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(version.String("ferman-agent"))
		return
	}

	fmt.Println(version.String("ferman-agent"))
	fmt.Println("Agent functionality is not implemented yet (phase F1).")
}
