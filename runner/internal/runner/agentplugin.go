package runner

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// agentPluginDir copies pluginDir into a new temp dir for the agent, leaving
// out evalsDir when it lies inside the plugin. The suite is copied below the
// plugin because the built-in eval gate expects it there, but an agent that
// can read a case's graders can pass them without doing what the case asks.
// The copy keeps every other file, with its mode, and symlinks as symlinks.
// The caller removes the returned dir.
func agentPluginDir(pluginDir, evalsDir string) (string, error) {
	excluded, err := filepath.Rel(pluginDir, evalsDir)
	if err != nil || excluded == "." || excluded == ".." || strings.HasPrefix(excluded, ".."+string(filepath.Separator)) {
		excluded = "" // the suite is not inside the plugin: nothing to leave out
	}
	root, err := os.MkdirTemp("", "ldd-eval-plugin-")
	if err != nil {
		return "", fmt.Errorf("runner: plugin copy: %w", err)
	}
	// The plugin keeps its own directory name: claude reads the plugin's name
	// from its manifest, and a skill's base directory shows this path.
	dst := filepath.Join(root, filepath.Base(pluginDir))
	if err := copyTree(pluginDir, dst, excluded); err != nil {
		_ = os.RemoveAll(root) // best-effort cleanup of a partial copy
		return "", fmt.Errorf("runner: plugin copy: %w", err)
	}
	return dst, nil
}

// copyTree copies src to dst, skipping the subtree at the relative path skip.
func copyTree(src, dst, skip string) error {
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return fmt.Errorf("relative path of %s: %w", p, err)
		}
		if skip != "" && rel == skip {
			return filepath.SkipDir
		}
		return copyEntry(p, filepath.Join(dst, rel), d)
	})
	if err != nil {
		return fmt.Errorf("copy %s: %w", src, err)
	}
	return nil
}

// copyEntry copies one walked entry: a symlink as a symlink, a directory as
// an empty directory with its mode, a file with its contents and mode.
func copyEntry(p, target string, d fs.DirEntry) error {
	info, err := d.Info()
	if err != nil {
		return fmt.Errorf("stat %s: %w", p, err)
	}
	switch {
	case d.Type()&fs.ModeSymlink != 0:
		link, err := os.Readlink(p)
		if err != nil {
			return fmt.Errorf("read link %s: %w", p, err)
		}
		if err := os.Symlink(link, target); err != nil {
			return fmt.Errorf("link %s: %w", target, err)
		}
		return nil
	case d.IsDir():
		if err := os.MkdirAll(target, info.Mode().Perm()|0o700); err != nil {
			return fmt.Errorf("mkdir %s: %w", target, err)
		}
		return nil
	default:
		return copyFile(p, target, info.Mode().Perm())
	}
}

func copyFile(src, dst string, perm fs.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open %s: %w", src, err)
	}
	defer func() { _ = in.Close() }() // read-only: a close error loses nothing
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return fmt.Errorf("create %s: %w", dst, err)
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close() // the copy error is the one to report
		return fmt.Errorf("copy to %s: %w", dst, err)
	}
	if err := out.Close(); err != nil {
		return fmt.Errorf("close %s: %w", dst, err)
	}
	return nil
}

// withScaffoldBin puts <workDir>/.bin first on PATH when the scaffold made it.
// Scaffolds put the fixture's pinned tools there, so the agent runs the same
// versions the postchecks do, whatever else the host has installed.
func withScaffoldBin(env []string, workDir string) []string {
	bin := filepath.Join(workDir, ".bin")
	if info, err := os.Stat(bin); err != nil || !info.IsDir() {
		return env
	}
	out := make([]string, 0, len(env)+1)
	path := ""
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, "PATH="); ok {
			path = v // the last PATH wins, as it does for exec
			continue
		}
		out = append(out, kv)
	}
	if path == "" {
		return append(out, "PATH="+bin)
	}
	return append(out, "PATH="+bin+string(os.PathListSeparator)+path)
}
