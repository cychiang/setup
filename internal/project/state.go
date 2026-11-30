package project

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/cychiang/setup/internal/tree"
)

// A digest names the state of one path in one comparable string, so the planner
// decides keep, write or conflict by comparing three values: what the plan
// wants, what the lock recorded, and what is on disk.
//
//	file:<sha256>   a regular file, or a managed block body
//	link:<target>   a symlink and where it points
//	tree:<sha256>   a real directory, hashed over the files and links inside it
//	other           anything else a hand could leave there
func fileDigest(data []byte) string { return "file:" + tree.SHA(data) }

func linkDigest(target string) string { return "link:" + target }

// Digest is the state this entry asks for.
func (f PlanFile) Digest() string {
	if f.Link != "" {
		return linkDigest(f.Link)
	}
	return fileDigest(f.Data)
}

// Digest is the state the lock recorded.
func (f LockFile) Digest() string {
	if f.Tree != "" {
		return "tree:" + f.Tree
	}
	if f.Link != "" {
		return linkDigest(f.Link)
	}
	return "file:" + f.SHA256
}

// treeDigest hashes a directory's members, given as relative path to digest.
func treeDigest(members map[string]string) string {
	paths := make([]string, 0, len(members))
	for p := range members {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var sb strings.Builder
	for _, p := range paths {
		fmt.Fprintf(&sb, "%s\x00%s\n", p, members[p])
	}
	return tree.SHA([]byte(sb.String()))
}

// observePath reads one path without following a link. ok is false when nothing is there.
func observePath(abs string) (digest string, ok bool, err error) {
	fi, err := os.Lstat(abs)
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	switch {
	case fi.Mode()&fs.ModeSymlink != 0:
		target, err := os.Readlink(abs)
		if err != nil {
			return "", false, err
		}
		return linkDigest(target), true, nil
	case fi.Mode().IsRegular():
		data, err := os.ReadFile(abs)
		if err != nil {
			return "", false, err
		}
		return fileDigest(data), true, nil
	case fi.IsDir():
		members := map[string]string{}
		err := filepath.WalkDir(abs, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			dg, _, err := observePath(p)
			if err != nil {
				return err
			}
			rel, err := filepath.Rel(abs, p)
			members[filepath.ToSlash(rel)] = dg
			return err
		})
		if err != nil {
			return "", false, err
		}
		return "tree:" + treeDigest(members), true, nil
	default:
		return "other", true, nil
	}
}

// observe reads the current state of a unit as a digest. It never follows a
// link, and it refuses a path that runs through a symlink.
func observe(root string, u unit) (digest string, ok bool, err error) {
	if isBlockFile(u.path) {
		data, err := readIfExists(filepath.Join(root, filepath.FromSlash(u.path)))
		if err != nil {
			return "", false, err
		}
		segs, err := parseSegs(data)
		if err != nil {
			return "", false, fmt.Errorf("%s: %w", u.path, err)
		}
		body, ok := blockBodies(segs)[u.bundle]
		return fileDigest([]byte(body)), ok, nil
	}
	if err := checkAncestors(root, u.path); err != nil {
		return "", false, err
	}
	return observePath(filepath.Join(root, filepath.FromSlash(u.path)))
}

// checkAncestors refuses a path whose parent directories include a symlink.
// Setup creates links only as the last element of a path, so a link above that
// is foreign and could point outside the project.
func checkAncestors(root, rel string) error {
	parts := strings.Split(rel, "/")
	for i := 1; i < len(parts); i++ {
		dir := path.Join(parts[:i]...)
		fi, err := os.Lstat(filepath.Join(root, filepath.FromSlash(dir)))
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if fi.Mode()&fs.ModeSymlink != 0 {
			return fmt.Errorf("refusing to touch %s: %s is a symlink that setup did not create", rel, dir)
		}
	}
	return nil
}
