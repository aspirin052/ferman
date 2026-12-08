// Package signtool implements the ferman-sign command: generating the release
// signing key, signing release artifacts and verifying them.
package signtool

import (
	"crypto/ed25519"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/aspirin052/ferman/internal/signing"
)

// KeyEnv is the environment variable CI uses to pass the private key (PEM
// text) so it never has to be written to disk.
const KeyEnv = "FERMAN_SIGNING_KEY"

const usage = `usage:
  ferman-sign keygen -out DIR [-name NAME]
  ferman-sign sign   (-key FILE | $` + KeyEnv + `) -version VERSION FILE...
  ferman-sign verify [-pub FILE]... FILE...
  ferman-sign keyid  -pub FILE

keygen  creates NAME.key (private, mode 0600) and NAME.pub in DIR.
sign    writes FILE.sig next to each FILE.
verify  checks FILE against FILE.sig; without -pub it uses the keys built into
        this binary, exactly as the agent will.
`

// Env abstracts the process environment for tests.
type Env struct {
	Stdout, Stderr io.Writer
	Getenv         func(string) string
	Now            func() time.Time
}

// Run executes the command line args (without the program name) and returns
// the process exit code.
func Run(args []string, env Env) int {
	if len(args) == 0 {
		fmt.Fprint(env.Stderr, usage)
		return 2
	}
	var err error
	switch args[0] {
	case "keygen":
		err = keygen(args[1:], env)
	case "sign":
		err = sign(args[1:], env)
	case "verify":
		err = verify(args[1:], env)
	case "keyid":
		err = keyid(args[1:], env)
	case "-h", "-help", "--help", "help":
		fmt.Fprint(env.Stdout, usage)
		return 0
	default:
		err = fmt.Errorf("unknown command %q", args[0])
	}
	if err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintf(env.Stderr, "ferman-sign: %v\n", err)
		}
		return 1
	}
	return 0
}

func newFlagSet(name string, env Env) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	fs.Usage = func() { fmt.Fprint(env.Stderr, usage) }
	return fs
}

func keygen(args []string, env Env) error {
	fs := newFlagSet("keygen", env)
	out := fs.String("out", "", "directory to write the key pair into")
	name := fs.String("name", "ferman-release", "base name of the key files")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *out == "" || fs.NArg() != 0 {
		return errors.New("keygen: -out DIR is required")
	}

	pub, priv, err := signing.GenerateKey()
	if err != nil {
		return err
	}
	privPEM, err := signing.MarshalPrivateKeyPEM(priv)
	if err != nil {
		return err
	}
	pubPEM, err := signing.MarshalPublicKeyPEM(pub)
	if err != nil {
		return err
	}

	privPath := filepath.Join(*out, *name+".key")
	pubPath := filepath.Join(*out, *name+".pub")
	// O_EXCL: never overwrite an existing key; losing the release key would
	// strand every installed agent.
	if err := writeNew(privPath, privPEM, 0o600); err != nil {
		return err
	}
	if err := writeNew(pubPath, pubPEM, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(env.Stdout, "key id:      %s\nprivate key: %s\npublic key:  %s\n",
		signing.KeyID(pub), privPath, pubPath)
	return nil
}

func writeNew(path string, data []byte, perm os.FileMode) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func loadPrivateKey(path string, env Env) (ed25519.PrivateKey, error) {
	var data []byte
	switch {
	case path != "":
		var err error
		if data, err = os.ReadFile(path); err != nil {
			return nil, err
		}
	case env.Getenv(KeyEnv) != "":
		data = []byte(env.Getenv(KeyEnv))
	default:
		return nil, fmt.Errorf("no private key: pass -key FILE or set $%s", KeyEnv)
	}
	// The error from parsing never contains key material.
	return signing.ParsePrivateKeyPEM(data)
}

func sign(args []string, env Env) error {
	fs := newFlagSet("sign", env)
	keyPath := fs.String("key", "", "private key file (default: $"+KeyEnv+")")
	version := fs.String("version", "", "version recorded in the signature")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *version == "" || fs.NArg() == 0 {
		return errors.New("sign: -version and at least one FILE are required")
	}
	priv, err := loadPrivateKey(*keyPath, env)
	if err != nil {
		return err
	}
	for _, path := range fs.Args() {
		if err := signFile(priv, path, *version, env); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	return nil
}

func signFile(priv ed25519.PrivateKey, path, version string, env Env) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sig, err := signing.Sign(priv, filepath.Base(path), version, f, env.Now())
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".sig", sig, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(env.Stdout, "signed %s -> %s.sig\n", path, path)
	return nil
}

type pubList []string

func (p *pubList) String() string     { return fmt.Sprint(*p) }
func (p *pubList) Set(v string) error { *p = append(*p, v); return nil }

func verify(args []string, env Env) error {
	fs := newFlagSet("verify", env)
	var pubs pubList
	fs.Var(&pubs, "pub", "trusted public key file (repeatable; default: built-in keys)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return errors.New("verify: at least one FILE is required")
	}

	var kr *signing.KeyRing
	var err error
	if len(pubs) == 0 {
		kr, err = signing.TrustedKeyRing()
		if err == nil && kr.Len() == 0 {
			err = errors.New("this binary has no built-in trusted keys; pass -pub FILE")
		}
	} else {
		kr, err = loadKeyRing(pubs)
	}
	if err != nil {
		return err
	}

	failed := 0
	for _, path := range fs.Args() {
		p, err := verifyFile(kr, path)
		if err != nil {
			fmt.Fprintf(env.Stdout, "FAIL %s: %v\n", path, err)
			failed++
			continue
		}
		fmt.Fprintf(env.Stdout, "OK   %s (%s %s, sha256 %s)\n", path, p.Name, p.Version, p.SHA256)
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d file(s) failed verification", failed, fs.NArg())
	}
	return nil
}

func loadKeyRing(paths []string) (*signing.KeyRing, error) {
	keys := make([]ed25519.PublicKey, 0, len(paths))
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		pub, err := signing.ParsePublicKeyPEM(data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		keys = append(keys, pub)
	}
	return signing.NewKeyRing(keys...)
}

func verifyFile(kr *signing.KeyRing, path string) (*signing.Payload, error) {
	sig, err := readLimited(path+".sig", signing.MaxEnvelopeSize+1)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	p, err := signing.Verify(kr, sig, f)
	if err != nil {
		return nil, err
	}
	if p.Name != filepath.Base(path) {
		return nil, fmt.Errorf("signature is for %q, not %q", p.Name, filepath.Base(path))
	}
	return p, nil
}

func readLimited(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, limit))
}

func keyid(args []string, env Env) error {
	fs := newFlagSet("keyid", env)
	pubPath := fs.String("pub", "", "public key file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *pubPath == "" {
		return errors.New("keyid: -pub FILE is required")
	}
	data, err := os.ReadFile(*pubPath)
	if err != nil {
		return err
	}
	pub, err := signing.ParsePublicKeyPEM(data)
	if err != nil {
		return err
	}
	fmt.Fprintln(env.Stdout, signing.KeyID(pub))
	return nil
}
