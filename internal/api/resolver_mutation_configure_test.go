package api

import (
	"testing"

	"github.com/stashapp/stash/internal/identify"
	"github.com/stashapp/stash/internal/manager/config"
	"github.com/stashapp/stash/pkg/scraper"
	"github.com/stretchr/testify/require"
)

func TestValidateAutoIdentifyLibraries(t *testing.T) {
	scraperID := "scene-scraper"
	endpoint := "https://stash-box.example/graphql"

	tests := []struct {
		name       string
		libraries  []*config.AutoIdentifyLibraryConfig
		stashPaths []string
		wantError  bool
	}{
		{
			name:       "ordered scraper and Stash-Box sources",
			stashPaths: []string{"/library"},
			libraries: []*config.AutoIdentifyLibraryConfig{
				{
					Path: "/library",
					Sources: []*identify.Source{
						{Source: &scraper.Source{ScraperID: &scraperID}},
						{Source: &scraper.Source{StashBoxEndpoint: &endpoint}},
					},
				},
			},
		},
		{
			name:       "path nested inside a configured library",
			stashPaths: []string{"/library"},
			libraries: []*config.AutoIdentifyLibraryConfig{
				{Path: "/library/nested", Sources: []*identify.Source{{Source: &scraper.Source{ScraperID: &scraperID}}}},
			},
		},
		{
			name:       "path outside configured libraries",
			stashPaths: []string{"/library"},
			libraries: []*config.AutoIdentifyLibraryConfig{
				{Path: "/other", Sources: []*identify.Source{{Source: &scraper.Source{ScraperID: &scraperID}}}},
			},
			wantError: true,
		},
		{
			name:       "sibling path with shared prefix is outside library",
			stashPaths: []string{"/library"},
			libraries: []*config.AutoIdentifyLibraryConfig{
				{Path: "/library-backup", Sources: []*identify.Source{{Source: &scraper.Source{ScraperID: &scraperID}}}},
			},
			wantError: true,
		},
		{
			name:       "source must be configured",
			stashPaths: []string{"/library"},
			libraries: []*config.AutoIdentifyLibraryConfig{
				{Path: "/library", Sources: []*identify.Source{{}}},
			},
			wantError: true,
		},
		{
			name:       "source must have exactly one type",
			stashPaths: []string{"/library"},
			libraries: []*config.AutoIdentifyLibraryConfig{
				{
					Path: "/library",
					Sources: []*identify.Source{
						{Source: &scraper.Source{ScraperID: &scraperID, StashBoxEndpoint: &endpoint}},
					},
				},
			},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateAutoIdentifyLibraries(tt.libraries, tt.stashPaths)
			if tt.wantError {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestAutoScanConfigurationChanged(t *testing.T) {
	tests := []struct {
		name string
		old  []*config.AutoIdentifyLibraryConfig
		next []*config.AutoIdentifyLibraryConfig
		want bool
	}{
		{
			name: "identification-only settings do not refresh watcher",
			old:  []*config.AutoIdentifyLibraryConfig{{Path: "/library"}},
			next: []*config.AutoIdentifyLibraryConfig{{
				Path:         "/library",
				AutoIdentify: true,
			}},
			want: false,
		},
		{
			name: "enabling scan refreshes watcher",
			old:  []*config.AutoIdentifyLibraryConfig{{Path: "/library"}},
			next: []*config.AutoIdentifyLibraryConfig{{
				Path:     "/library",
				AutoScan: true,
			}},
			want: true,
		},
		{
			name: "disabling scan refreshes watcher",
			old:  []*config.AutoIdentifyLibraryConfig{{Path: "/library", AutoScan: true}},
			next: []*config.AutoIdentifyLibraryConfig{{Path: "/library"}},
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := autoScanConfigurationChanged(tt.old, tt.next); got != tt.want {
				t.Fatalf("autoScanConfigurationChanged() = %v, want %v", got, tt.want)
			}
		})
	}
}
