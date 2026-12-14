package module

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// entries returns the regular files in a tarball, keyed by their path inside it.
func entries(t *testing.T, tarball []byte) map[string]string {
	t.Helper()
	gz, err := gzip.NewReader(bytes.NewReader(tarball))
	if err != nil {
		t.Fatalf("gzip: %v", err)
	}
	defer func() { _ = gz.Close() }()
	out := map[string]string{}
	reader := tar.NewReader(gz)
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("tar: %v", err)
		}
		data, err := io.ReadAll(reader)
		if err != nil {
			t.Fatalf("reading %s: %v", header.Name, err)
		}
		out[header.Name] = string(data)
	}
	return out
}

func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, body := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestTarballKeepsPathsRelativeToTheModuleDirectory(t *testing.T) {
	root := writeTree(t, map[string]string{
		"main.tf":                 "resource {}",
		"examples/simple/main.tf": "module {}",
	})

	tarball, err := buildTarball(root)
	if err != nil {
		t.Fatalf("buildTarball: %v", err)
	}

	got := entries(t, tarball)
	if got["main.tf"] != "resource {}" || got["examples/simple/main.tf"] != "module {}" {
		t.Fatalf("unexpected entries: %v", got)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 entries, got %v", got)
	}
}

// The exclusions are the security-relevant part: a tfstate or tfvars left in a module directory
// would otherwise be published to everyone who can read the module.
func TestTarballExcludesStateCachesAndVariableFiles(t *testing.T) {
	root := writeTree(t, map[string]string{
		"main.tf":                      "resource {}",
		"terraform.tfstate":            `{"outputs":{"password":"hunter2"}}`,
		"terraform.tfstate.backup":     "{}",
		"secrets.auto.tfvars":          `password = "hunter2"`,
		"prod.tfvars.json":             `{"password":"hunter2"}`,
		".terraform.lock.hcl":          "provider {}",
		".terraform/providers/aws":     "binary",
		".git/objects/ab/cdef":         "blob",
		"examples/simple/main.tf":      "module {}",
		"examples/simple/.terraform/x": "cache",
	})

	tarball, err := buildTarball(root)
	if err != nil {
		t.Fatalf("buildTarball: %v", err)
	}

	got := entries(t, tarball)
	want := map[string]bool{"main.tf": true, "examples/simple/main.tf": true}
	for name := range got {
		if !want[name] {
			t.Errorf("published %s, which should have been excluded", name)
		}
	}
	if len(got) != len(want) {
		t.Errorf("want %v, got %v", want, got)
	}
}

// The registry records a sha256 and refuses a republish, so the same tree has to pack identically:
// a per-file mtime would make every publish a different digest.
func TestTarballIsByteIdenticalForTheSameTree(t *testing.T) {
	files := map[string]string{"main.tf": "resource {}", "variables.tf": "variable {}"}
	one, two := writeTree(t, files), writeTree(t, files)
	// Backdate one tree a year. Without this the two are written in the same second and the test
	// passes even when the header carries the file's real mtime.
	for name := range files {
		stamp := time.Now().AddDate(-1, 0, 0)
		if err := os.Chtimes(filepath.Join(two, name), stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	first, err := buildTarball(one)
	if err != nil {
		t.Fatal(err)
	}
	second, err := buildTarball(two)
	if err != nil {
		t.Fatal(err)
	}

	if sha256.Sum256(first) != sha256.Sum256(second) {
		t.Fatal("the same tree packed to two different digests")
	}
}

func TestTarballRefusesAnEmptyOrMissingDirectory(t *testing.T) {
	if _, err := buildTarball(t.TempDir()); err == nil {
		t.Error("an empty directory should not publish")
	}
	if _, err := buildTarball(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Error("a missing directory should not publish")
	}
	file := filepath.Join(t.TempDir(), "main.tf")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := buildTarball(file); err == nil {
		t.Error("a file is not a module directory")
	}
}
