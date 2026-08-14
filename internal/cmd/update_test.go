package cmd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sxwebdev/skills/internal/config"
	"github.com/sxwebdev/skills/internal/gitutil"
)

func TestNormalizeFolder(t *testing.T) {
	t.Parallel()
	// normalizeFolder slash-converts only on Windows (filepath.ToSlash is a no-op
	// on Unix) and trims a trailing separator. PathInRepo is always built with
	// OS-native separators, so on this platform the meaningful cases are the
	// already-slash forms; backslash inputs do not occur here.
	cases := []struct {
		name, in, want string
	}{
		{"plain", "skills/foo", "skills/foo"},
		{"trailing slash", "skills/foo/", "skills/foo"},
		{"nested", "a/b/c", "a/b/c"},
		{"empty", "", ""},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := normalizeFolder(tt.in); got != tt.want {
				t.Errorf("normalizeFolder(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestFolderChanged(t *testing.T) {
	t.Parallel()

	// A real folder whose on-disk SHA1 we can compute, to exercise the
	// mixed-kind recompute branch the way update does on a legacy baseline.
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("body"), 0o644); err != nil {
		t.Fatal(err)
	}
	sha1Hash, err := gitutil.ComputeFolderHash(dir)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		skill   config.SkillInfo
		newHash string
		newKind string
		want    bool
	}{
		{
			name:    "same kind equal hash -> unchanged",
			skill:   config.SkillInfo{FolderHash: "abc", HashKind: config.HashKindTreeSHA},
			newHash: "abc", newKind: config.HashKindTreeSHA, want: false,
		},
		{
			name:    "same kind different hash -> changed",
			skill:   config.SkillInfo{FolderHash: "abc", HashKind: config.HashKindTreeSHA},
			newHash: "xyz", newKind: config.HashKindTreeSHA, want: true,
		},
		{
			name:    "legacy sha1 baseline still matches on-disk -> unchanged",
			skill:   config.SkillInfo{FolderHash: sha1Hash, HashKind: config.HashKindSHA1},
			newHash: "treesha", newKind: config.HashKindTreeSHA, want: false,
		},
		{
			name:    "legacy sha1 baseline differs from on-disk -> changed",
			skill:   config.SkillInfo{FolderHash: "deadbeef", HashKind: config.HashKindSHA1},
			newHash: "treesha", newKind: config.HashKindTreeSHA, want: true,
		},
		{
			name:    "empty stored kind treated as sha1 -> unchanged when on-disk matches",
			skill:   config.SkillInfo{FolderHash: sha1Hash, HashKind: ""},
			newHash: "treesha", newKind: config.HashKindTreeSHA, want: false,
		},
		{
			name:    "unknown stored kind cannot be recomputed -> changed",
			skill:   config.SkillInfo{FolderHash: "abc", HashKind: "md5"},
			newHash: "treesha", newKind: config.HashKindTreeSHA, want: true,
		},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := folderChanged(tt.skill, dir, tt.newHash, tt.newKind)
			if err != nil {
				t.Fatalf("folderChanged: %v", err)
			}
			if got != tt.want {
				t.Errorf("folderChanged = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFolderChangedRecomputeError(t *testing.T) {
	t.Parallel()
	// A non-existent dir makes ComputeFolderHash fail, so the recompute branch
	// must surface the error rather than report a (false) change.
	skill := config.SkillInfo{FolderHash: "x", HashKind: config.HashKindSHA1}
	_, err := folderChanged(skill, filepath.Join(t.TempDir(), "missing"), "y", config.HashKindTreeSHA)
	if err == nil {
		t.Fatal("expected error from recompute on missing dir, got nil")
	}
}

func TestOfferRemoveMissing(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		if got := offerRemoveMissing(newConfig(), nil, false); got != 0 {
			t.Errorf("got %d, want 0", got)
		}
	})

	t.Run("dry-run reports but keeps", func(t *testing.T) {
		cfg := newConfig()
		cfg.Skills["gone"] = config.SkillInfo{Repo: "r"}
		got := offerRemoveMissing(cfg, []string{"gone"}, true)
		if got != 1 {
			t.Errorf("would-remove count = %d, want 1", got)
		}
		if _, ok := cfg.Skills["gone"]; !ok {
			t.Error("dry-run must not delete the skill")
		}
	})

	t.Run("non-interactive declines removal", func(t *testing.T) {
		// In `go test` stdin is not a TTY, so prompt.Confirm returns its default
		// (false) and nothing is removed — a non-interactive update never deletes.
		cfg := newConfig()
		cfg.Skills["gone"] = config.SkillInfo{Repo: "r"}
		got := offerRemoveMissing(cfg, []string{"gone"}, false)
		if got != 0 {
			t.Errorf("removed = %d, want 0 when confirmation declined", got)
		}
		if _, ok := cfg.Skills["gone"]; !ok {
			t.Error("declined removal must keep the skill")
		}
	})

	t.Run("name absent from config is skipped", func(t *testing.T) {
		cfg := newConfig()
		if got := offerRemoveMissing(cfg, []string{"never-installed"}, false); got != 0 {
			t.Errorf("got %d, want 0", got)
		}
	})
}
