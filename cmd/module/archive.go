package module

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// skipDirs are never published: .git is history, .terraform is a provider cache, and both dwarf the
// module itself.
var skipDirs = map[string]bool{".git": true, ".terraform": true}

// skipFile reports whether a file is excluded from the tarball. State files are the reason this
// exists at all: a tfstate in a module directory holds resource attributes and sometimes secrets,
// and publishing one would hand it to everyone who can read the module.
func skipFile(name string) bool {
	return strings.Contains(name, ".tfstate") ||
		name == ".terraform.lock.hcl" ||
		strings.HasSuffix(name, ".tfvars") ||
		strings.HasSuffix(name, ".tfvars.json")
}

// buildTarball packs dir into a gzipped tar with paths relative to dir, which is the layout
// terraform expects when it unpacks a module. Symlinks are followed only to regular files inside
// dir; anything else is skipped rather than published as a dangling link.
func buildTarball(dir string) ([]byte, error) {
	root, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("resolving %s: %w", dir, err)
	}
	info, err := os.Stat(root)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", dir, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", dir)
	}

	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	files := 0

	walkErr := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			if skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		// Stat, not the DirEntry's type: a symlink to a regular file inside the module is a file
		// worth publishing, and a symlink to anything else is not.
		st, err := os.Stat(path)
		if err != nil || !st.Mode().IsRegular() {
			return nil
		}
		if skipFile(d.Name()) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		header := &tar.Header{
			Name: filepath.ToSlash(rel),
			Mode: int64(st.Mode().Perm()),
			Size: int64(len(data)),
			// A fixed time, so publishing the same tree twice produces the same digest.
			ModTime:  time.Unix(0, 0),
			Typeflag: tar.TypeReg,
		}
		if err := tw.WriteHeader(header); err != nil {
			return err
		}
		if _, err := tw.Write(data); err != nil {
			return err
		}
		files++
		return nil
	})
	if walkErr != nil {
		return nil, fmt.Errorf("packing %s: %w", dir, walkErr)
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	if files == 0 {
		return nil, fmt.Errorf("%s contains no files to publish", dir)
	}
	return buf.Bytes(), nil
}
