// Command ferman-sign manages FERMAN's Ed25519 release signing key and signs
// and verifies release artifacts. See docs/guncelleme-anahtari.md.
package main

import (
	"os"
	"time"

	"github.com/aspirin052/ferman/internal/signtool"
)

func main() {
	os.Exit(signtool.Run(os.Args[1:], signtool.Env{
		Stdout: os.Stdout,
		Stderr: os.Stderr,
		Getenv: os.Getenv,
		Now:    time.Now,
	}))
}
