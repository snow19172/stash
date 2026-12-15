package manager

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/stashapp/stash/internal/manager/config"
	"github.com/stashapp/stash/pkg/models"
)

func TestShouldAutoIdentifySceneHonorsIgnoreOrganized(t *testing.T) {
	tests := []struct {
		name            string
		scene           *models.Scene
		ignoreOrganized bool
		want            bool
	}{
		{
			name:            "organized scenes remain included by default",
			scene:           &models.Scene{Organized: true},
			ignoreOrganized: false,
			want:            true,
		},
		{
			name:            "organized scenes can be ignored",
			scene:           &models.Scene{Organized: true},
			ignoreOrganized: true,
			want:            false,
		},
		{
			name:            "unorganized scenes remain included",
			scene:           &models.Scene{},
			ignoreOrganized: true,
			want:            true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := shouldAutoIdentifyScene(tt.scene, tt.ignoreOrganized); got != tt.want {
				t.Fatalf("shouldAutoIdentifyScene() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestQueueWatchedFileDeduplicatesAndReschedulesChanges(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "video.mp4")
	fw := &fileWatcher{
		scanQueue:    make(chan string, 1),
		pendingFiles: make(map[string]bool),
	}
	manager := &Manager{}

	manager.queueWatchedFile(ctx, path, fw)
	if got := <-fw.scanQueue; got != path {
		t.Fatalf("queued path = %q, want %q", got, path)
	}

	manager.queueWatchedFile(ctx, path, fw)
	if !fw.completePendingFile(path) {
		t.Fatal("expected a change during the pending scan to request a rescan")
	}
	if fw.completePendingFile(path) {
		t.Fatal("expected the rescheduled scan to clear the pending path")
	}
}

func TestPathsForAutoIdentifyScan(t *testing.T) {
	tempDir := t.TempDir()
	configuredPath := filepath.Join(tempDir, "library", "configured")
	subdirectory := filepath.Join(configuredPath, "subdirectory")
	if err := os.MkdirAll(subdirectory, 0755); err != nil {
		t.Fatal(err)
	}
	videoPath := filepath.Join(subdirectory, "video.mp4")
	if err := os.WriteFile(videoPath, []byte("video"), 0600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name      string
		scanPaths []string
		want      []string
	}{
		{
			name: "default scan includes the configured path",
			want: []string{configuredPath},
		},
		{
			name:      "nested scan stays scoped to its subdirectory",
			scanPaths: []string{subdirectory},
			want:      []string{subdirectory},
		},
		{
			name:      "parent scan is narrowed to the configured path",
			scanPaths: []string{tempDir},
			want:      []string{configuredPath},
		},
		{
			name:      "file scan is narrowed to its directory",
			scanPaths: []string{videoPath},
			want:      []string{subdirectory},
		},
		{
			name:      "unrelated scan is ignored",
			scanPaths: []string{filepath.Join(tempDir, "other")},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pathsForAutoIdentifyScan(tt.scanPaths, configuredPath)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("pathsForAutoIdentifyScan() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAutoIdentifyRuleForPathUsesMostSpecificConfiguredPath(t *testing.T) {
	broadRule := &config.AutoIdentifyLibraryConfig{
		Path:         "/library",
		AutoIdentify: true,
	}
	nestedRule := &config.AutoIdentifyLibraryConfig{
		Path:         "/library/nested",
		AutoIdentify: true,
	}
	rules := []*config.AutoIdentifyLibraryConfig{broadRule, nestedRule}

	if got := autoIdentifyRuleForPath(rules, "/library/nested/video.mp4"); got != nestedRule {
		t.Fatalf("autoIdentifyRuleForPath() = %p, want nested rule %p", got, nestedRule)
	}
	if got := autoIdentifyRuleForPath(rules, "/library/video.mp4"); got != broadRule {
		t.Fatalf("autoIdentifyRuleForPath() = %p, want broad rule %p", got, broadRule)
	}
	if got := autoIdentifyRuleForPath(rules, "/library-other/video.mp4"); got != nil {
		t.Fatalf("autoIdentifyRuleForPath() = %p, want nil", got)
	}
}
