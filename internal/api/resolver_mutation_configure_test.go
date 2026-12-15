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
package api

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/stashapp/stash/internal/manager/config"
	"github.com/stashapp/stash/pkg/models"
)

func TestSetVideoCodec(t *testing.T) {
	hevc := models.GeneratedVideoCodecHevc
	av1 := models.GeneratedVideoCodecAv1
	onlyH264AndHevc := func(c models.GeneratedVideoCodec) bool { return c != models.GeneratedVideoCodecAv1 }

	c := config.InitializeEmpty()

	assert.NoError(t, setVideoCodec(c, config.PreviewCodec, nil, c.GetPreviewCodec(), onlyH264AndHevc), "nil is a no-op")
	assert.Equal(t, models.GeneratedVideoCodecH264, c.GetPreviewCodec())

	assert.NoError(t, setVideoCodec(c, config.PreviewCodec, &hevc, c.GetPreviewCodec(), onlyH264AndHevc))
	assert.Equal(t, hevc, c.GetPreviewCodec())

	assert.Error(t, setVideoCodec(c, config.PreviewCodec, &av1, c.GetPreviewCodec(), onlyH264AndHevc), "unsupported codec rejected")
	assert.Equal(t, hevc, c.GetPreviewCodec(), "rejected codec not stored")

	// ffmpeg lost HEVC after it was saved: re-sending the unchanged value must not fail the save
	noneSupported := func(models.GeneratedVideoCodec) bool { return false }
	assert.NoError(t, setVideoCodec(c, config.PreviewCodec, &hevc, c.GetPreviewCodec(), noneSupported))
}
