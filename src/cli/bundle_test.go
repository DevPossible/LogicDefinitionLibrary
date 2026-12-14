package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestBundleRoundTrip(t *testing.T) {
	dir := fixture(t)
	a, b, m := filepath.Join(dir, "discount.ldl.ton"), filepath.Join(dir, "round.ldl.ton"), filepath.Join(dir, "ldl.ton")
	dest := filepath.Join(dir, "pricing.bundle.ton")
	other := filepath.Join(dir, "other.bundle.ton")
	run(t, "", "bundle", a, b, m, "--out", dest)
	run(t, "", "bundle", "--root", dir, m, b, a, "--out", other)
	if !bytes.Equal(read(t, dest), read(t, other)) || bytes.Contains(read(t, dest), []byte(dir)) {
		t.Fatal("machine dependent or unstable bundle")
	}
	run(t, "fresh", "bundle", a, b, "--out", a)
	original := run(t, "", "plan", "--manifest", m)
	extracted := filepath.Join(dir, "unpacked")
	run(t, "", "unbundle", dest, "--out", extracted)
	run(t, "fresh", "unbundle", dest, "--out", extracted)
	for _, p := range []string{a, b, m} {
		if !bytes.Equal(read(t, p), read(t, filepath.Join(extracted, filepath.Base(p)))) {
			t.Fatal("member bytes changed")
		}
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
	}
	if run(t, "", "plan", "--bundle", dest) != original {
		t.Fatal("bundle changed the lock")
	}
	generated := filepath.Join(dir, "out")
	run(t, "", "translate", "--bundle", dest, "--out", generated)
	run(t, "", "verify", "--bundle", dest, "--out", generated, "--locked", "--offline")
	run(t, "invalid bundle manifest", "plan", "--bundle", dest, "--manifest", "../ldl.ton")
}

func TestRejectInvalidBundle(t *testing.T) {
	dir := fixture(t)
	a, b := filepath.Join(dir, "discount.ldl.ton"), filepath.Join(dir, "round.ldl.ton")
	dest := filepath.Join(dir, "test.bundle.ton")
	run(t, "duplicate", "bundle", a, a, "--out", dest)
	run(t, "two or more", "bundle", a, "--out", dest)
	run(t, "", "bundle", a, b, "--out", dest)
	content, err := readBundle(dest)
	if err != nil {
		t.Fatal(err)
	}
	run(t, "nested bundles", "bundle", dest, a, "--out", filepath.Join(dir, "other.ton"))
	for _, tc := range []struct{ name, want string }{
		{"../escape", "unsafe"}, {"D:/path", "unsafe"}, {".git/hooks/post-merge", "unsafe"}, {"ROUND.ldl.ton", "duplicate"},
		{"round.ldl.ton/other", "both a file and a directory"}, {"alias.ton", "membership digest"},
	} {
		content.Members[0].Path = tc.name
		write(t, dest, encode(content))
		run(t, tc.want, "read", dest)
	}
	content.Members[0].Bytes[1] = 'x'
	write(t, dest, encode(content))
	run(t, "SHA-256 mismatch", "unbundle", dest, "--out", filepath.Join(dir, "no"))
}
