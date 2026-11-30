// Package project plans and applies bundle installs into a project tree.
package project

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"

	"github.com/cychiang/setup/internal/semver"
)

const (
	ConfigFile = "setup.yaml"
	LockName   = "setup.lock"

	LockFormatVersion = 2
)

// Config is setup.yaml.
type Config struct {
	Catalog string   `yaml:"catalog"`
	Bundles []string `yaml:"bundles"`
	Disable []string `yaml:"disable,omitempty"`
}

func LoadConfig(root string) (Config, error) {
	data, err := os.ReadFile(filepath.Join(root, ConfigFile))
	if err != nil {
		return Config{}, err
	}
	var c Config
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil {
		return Config{}, fmt.Errorf("%s: %w", ConfigFile, err)
	}
	return c, nil
}

func SaveConfig(root string, c Config) error {
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	p := filepath.Join(root, ConfigFile)
	if old, err := os.ReadFile(p); err == nil && bytes.Equal(old, data) {
		return nil
	}
	return writeAtomic(p, data)
}

// WithBase returns bundles with base first and no duplicates, the rest sorted.
func WithBase(bundles []string) []string {
	seen := map[string]bool{"base": true}
	rest := []string{}
	for _, b := range bundles {
		if !seen[b] {
			seen[b] = true
			rest = append(rest, b)
		}
	}
	sort.Strings(rest)
	return append([]string{"base"}, rest...)
}

// SourceDev marks a bundle built from a local working catalog. Its archive_sha256 is empty.
const SourceDev = "dev"

type LockBundle struct {
	Name          string         `json:"name"`
	Version       semver.Version `json:"version"`
	ArchiveSHA256 string         `json:"archive_sha256"`
	Source        string         `json:"source,omitempty"`
}

func (b LockBundle) Dev() bool { return b.Source == SourceDev }

// DevBundles names the bundles in the lock that were built from a local catalog.
func (l Lock) DevBundles() []string {
	var out []string
	for _, b := range l.Bundles {
		if b.Dev() {
			out = append(out, b.Name)
		}
	}
	return out
}

// LockFile covers a whole file, or for AGENTS.md and CLAUDE.md the managed block of Bundle.
type LockFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256,omitempty"`
	Link   string `json:"link,omitempty"`
	Bundle string `json:"bundle"`

	// Tree is the digest of a whole directory copy. Only a migrated version 1
	// lock carries one, for a skill copied into .claude/skills; it is never written.
	Tree string `json:"-"`
}

// Lock is setup.lock.
type Lock struct {
	FormatVersion int          `json:"format_version"`
	Bundles       []LockBundle `json:"bundles"`
	Files         []LockFile   `json:"files"`
}

func (l Lock) JSON() ([]byte, error) {
	if l.Bundles == nil {
		l.Bundles = []LockBundle{}
	}
	if l.Files == nil {
		l.Files = []LockFile{}
	}
	b, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

func (l Lock) Bundle(name string) (LockBundle, bool) {
	for _, b := range l.Bundles {
		if b.Name == name {
			return b, true
		}
	}
	return LockBundle{}, false
}

// LoadLock returns an empty lock when the file does not exist.
func LoadLock(root string) (Lock, error) {
	data, err := os.ReadFile(filepath.Join(root, LockName))
	if errors.Is(err, fs.ErrNotExist) {
		return Lock{FormatVersion: LockFormatVersion}, nil
	}
	if err != nil {
		return Lock{}, err
	}
	var l Lock
	if err := json.Unmarshal(data, &l); err != nil {
		return Lock{}, fmt.Errorf("%s: %w", LockName, err)
	}
	switch l.FormatVersion {
	case LockFormatVersion:
	case 1:
		l.Files = migrateV1(l.Files)
	default:
		return Lock{}, fmt.Errorf("%s: unsupported format_version %d (want %d)", LockName, l.FormatVersion, LockFormatVersion)
	}
	return l, nil
}

func saveLock(root string, l Lock) error {
	data, err := l.JSON()
	if err != nil {
		return err
	}
	p := filepath.Join(root, LockName)
	if old, err := os.ReadFile(p); err == nil && bytes.Equal(old, data) {
		return nil
	}
	return writeAtomic(p, data)
}

// linkAtomic points the symlink at p to target. It builds the link under a temp
// name in the same directory and renames it into place. A correct link needs no call.
func linkAtomic(p, target string) error {
	dir := filepath.Dir(p)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	var tmp string
	for i := 0; ; i++ {
		tmp = filepath.Join(dir, fmt.Sprintf(".setup-tmp-%d-%d", os.Getpid(), i))
		err := os.Symlink(target, tmp)
		if err == nil {
			break
		}
		if !errors.Is(err, fs.ErrExist) || i > 100 {
			return err
		}
	}
	if fi, err := os.Lstat(p); err == nil && fi.IsDir() {
		if err := os.RemoveAll(p); err != nil {
			os.Remove(tmp)
			return err
		}
	}
	if err := os.Rename(tmp, p); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// removePath unlinks a file or link. A real directory goes with its contents;
// RemoveAll does not follow links inside it, and the caller has already
// refused any path that runs through a link.
func removePath(p string) error {
	if fi, err := os.Lstat(p); err == nil && fi.IsDir() {
		return os.RemoveAll(p)
	}
	return os.Remove(p)
}

func writeAtomic(p string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(p), ".setup-tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(f.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(f.Name(), p)
}
