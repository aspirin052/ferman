package signtool

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

type result struct {
	code           int
	stdout, stderr string
}

func run(t *testing.T, envVars map[string]string, args ...string) result {
	t.Helper()
	var out, errb bytes.Buffer
	code := Run(args, Env{
		Stdout: &out,
		Stderr: &errb,
		Getenv: func(k string) string { return envVars[k] },
		Now:    func() time.Time { return time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC) },
	})
	return result{code, out.String(), errb.String()}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestKeygenSignVerify(t *testing.T) {
	dir := t.TempDir()
	if r := run(t, nil, "keygen", "-out", dir); r.code != 0 {
		t.Fatalf("keygen failed: %+v", r)
	}
	key := filepath.Join(dir, "ferman-release.key")
	pub := filepath.Join(dir, "ferman-release.pub")

	if runtime.GOOS != "windows" {
		st, err := os.Stat(key)
		if err != nil {
			t.Fatal(err)
		}
		if perm := st.Mode().Perm(); perm != 0o600 {
			t.Fatalf("private key mode = %o, want 600", perm)
		}
	}

	artifact := filepath.Join(dir, "ferman-agent.exe")
	writeFile(t, artifact, "binary")

	if r := run(t, nil, "sign", "-key", key, "-version", "v0.0.1", artifact); r.code != 0 {
		t.Fatalf("sign failed: %+v", r)
	}
	r := run(t, nil, "verify", "-pub", pub, artifact)
	if r.code != 0 || !strings.HasPrefix(r.stdout, "OK") {
		t.Fatalf("verify failed: %+v", r)
	}

	writeFile(t, artifact, "binarY")
	if r := run(t, nil, "verify", "-pub", pub, artifact); r.code == 0 || !strings.HasPrefix(r.stdout, "FAIL") {
		t.Fatalf("tampered artifact verified: %+v", r)
	}
}

func TestSignWithKeyFromEnv(t *testing.T) {
	dir := t.TempDir()
	run(t, nil, "keygen", "-out", dir)
	keyPEM, err := os.ReadFile(filepath.Join(dir, "ferman-release.key"))
	if err != nil {
		t.Fatal(err)
	}
	artifact := filepath.Join(dir, "a.bin")
	writeFile(t, artifact, "x")

	r := run(t, map[string]string{KeyEnv: string(keyPEM)}, "sign", "-version", "v1", artifact)
	if r.code != 0 {
		t.Fatalf("sign failed: %+v", r)
	}
	if strings.Contains(r.stdout+r.stderr, "PRIVATE KEY") {
		t.Fatal("private key material written to output")
	}
	if r := run(t, nil, "verify", "-pub", filepath.Join(dir, "ferman-release.pub"), artifact); r.code != 0 {
		t.Fatalf("verify failed: %+v", r)
	}
}

func TestKeygenRefusesOverwrite(t *testing.T) {
	dir := t.TempDir()
	if r := run(t, nil, "keygen", "-out", dir); r.code != 0 {
		t.Fatalf("keygen failed: %+v", r)
	}
	before, _ := os.ReadFile(filepath.Join(dir, "ferman-release.key"))
	if r := run(t, nil, "keygen", "-out", dir); r.code == 0 {
		t.Fatal("second keygen overwrote the key")
	}
	after, _ := os.ReadFile(filepath.Join(dir, "ferman-release.key"))
	if !bytes.Equal(before, after) {
		t.Fatal("private key changed")
	}
}

func TestVerifyRejectsRenamedArtifact(t *testing.T) {
	// A validly signed file must not be accepted under another name
	// (e.g. a signed uninstaller passed off as the agent).
	dir := t.TempDir()
	run(t, nil, "keygen", "-out", dir)
	key := filepath.Join(dir, "ferman-release.key")
	pub := filepath.Join(dir, "ferman-release.pub")

	src := filepath.Join(dir, "other.exe")
	writeFile(t, src, "payload")
	run(t, nil, "sign", "-key", key, "-version", "v1", src)

	dst := filepath.Join(dir, "ferman-agent.exe")
	writeFile(t, dst, "payload")
	sig, _ := os.ReadFile(src + ".sig")
	writeFile(t, dst+".sig", string(sig))

	r := run(t, nil, "verify", "-pub", pub, dst)
	if r.code == 0 || !strings.Contains(r.stdout, "not") {
		t.Fatalf("renamed artifact verified: %+v", r)
	}
}

func TestVerifyWithoutBuiltInKeys(t *testing.T) {
	dir := t.TempDir()
	artifact := filepath.Join(dir, "a.bin")
	writeFile(t, artifact, "x")
	// No production key is compiled in yet, so this must fail closed.
	if r := run(t, nil, "verify", artifact); r.code == 0 {
		t.Fatalf("verify without keys succeeded: %+v", r)
	}
}

func TestUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"bogus"},
		{"keygen"},
		{"sign", "x"},
		{"sign", "-version", "v1", "x"}, // no key
		{"verify"},
		{"keyid"},
	} {
		if r := run(t, nil, args...); r.code == 0 {
			t.Errorf("%v: exit 0, want failure", args)
		}
	}
}

func TestKeyID(t *testing.T) {
	dir := t.TempDir()
	gen := run(t, nil, "keygen", "-out", dir)
	r := run(t, nil, "keyid", "-pub", filepath.Join(dir, "ferman-release.pub"))
	id := strings.TrimSpace(r.stdout)
	if r.code != 0 || len(id) != 16 || !strings.Contains(gen.stdout, id) {
		t.Fatalf("keyid = %+v, keygen output %q", r, gen.stdout)
	}
}
