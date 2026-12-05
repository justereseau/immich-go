package upload

import (
	"context"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/simulot/immich-go/app"
	"github.com/simulot/immich-go/immich"
	"github.com/simulot/immich-go/internal/assets"
	"github.com/simulot/immich-go/internal/fileevent"
	"github.com/simulot/immich-go/internal/fshelper"
)

type deleteCall struct {
	ids   []string
	force bool
}

// choiceClient stubs the Immich endpoints used when a file is uploaded, replaced or removed,
// and records what was sent.
type choiceClient struct {
	immich.ImmichInterface
	uploads []string
	copies  []string
	deletes []deleteCall
}

func (c *choiceClient) AssetUpload(_ context.Context, a *assets.Asset) (immich.AssetResponse, error) {
	c.uploads = append(c.uploads, a.File.Name())
	return immich.AssetResponse{ID: "new-id", Status: immich.UploadCreated}, nil
}

func (c *choiceClient) CopyAsset(_ context.Context, sourceID, targetID string) error {
	c.copies = append(c.copies, sourceID+">"+targetID)
	return nil
}

func (c *choiceClient) DeleteAssets(_ context.Context, ids []string, force bool) error {
	c.deletes = append(c.deletes, deleteCall{ids: ids, force: force})
	return nil
}

const choiceServerID = "srv-id"

// handleWithChoices runs handleAsset on a local file "Takeout:Google Photos/photo.jpg" that is
// bigger than the server's copy of photo.jpg (advice SmallerOnServer) when withServerCopy is
// set, and not on the server at all otherwise. choices is the content of a --review-choices file.
func handleWithChoices(t *testing.T, choices string, withServerCopy bool) (*choiceClient, *assets.Asset) {
	t.Helper()

	uc, _ := newTestUpCmd(t)
	uc.app.Log().SetLogWriter(io.Discard)
	client := &choiceClient{}
	uc.client = app.Client{Immich: client}

	c, err := parseReviewChoices(strings.NewReader(choices))
	if err != nil {
		t.Fatal(err)
	}
	uc.choices = c

	date := time.Date(2023, 11, 14, 22, 13, 20, 0, time.UTC)
	if withServerCopy {
		uc.assetIndex.add(&assets.Asset{
			ID:               choiceServerID,
			File:             fshelper.FSName(nil, "photo.jpg"),
			OriginalFileName: "photo.jpg",
			FileSize:         1000,
			Checksum:         "sha-server",
			CaptureDate:      date,
		}, false)
	}

	fsys := namedFS{
		MapFS: fstest.MapFS{"Google Photos/photo.jpg": &fstest.MapFile{Data: []byte("local bytes")}},
		name:  "Takeout",
	}
	a := &assets.Asset{
		File:             fshelper.FSName(fsys, "Google Photos/photo.jpg"),
		OriginalFileName: "photo.jpg",
		FileSize:         2000,
		Checksum:         "sha-local",
		CaptureDate:      date,
	}
	ctx := context.Background()
	uc.app.FileProcessor().RecordAssetDiscovered(ctx, a.File, int64(a.FileSize), fileevent.DiscoveredImage)

	if err := uc.handleAsset(ctx, a, nil); err != nil {
		t.Fatalf("handleAsset: %v", err)
	}
	return client, a
}

const choiceFile = "Takeout:Google Photos/photo.jpg"

func TestHandleAssetReviewChoices(t *testing.T) {
	tests := []struct {
		name       string
		choices    string
		serverCopy bool
		uploads    int
		copies     int
		deletes    []deleteCall
		wantID     string // the ID the local asset ends with
	}{
		{
			name:       "no choice replaces the smaller server copy",
			choices:    "",
			serverCopy: true,
			uploads:    1,
			copies:     1,
			deletes:    []deleteCall{{ids: []string{choiceServerID}, force: true}},
			wantID:     "new-id",
		},
		{
			name:       "keep-server keeps the server copy and uploads nothing",
			choices:    "keep-server: " + choiceFile,
			serverCopy: true,
			wantID:     choiceServerID,
		},
		{
			name:       "keep-both uploads a new asset and deletes nothing",
			choices:    "keep-both: " + choiceFile,
			serverCopy: true,
			uploads:    1,
			wantID:     "new-id",
		},
		{
			name:       "skip touches neither the file nor the server",
			choices:    "skip: " + choiceFile,
			serverCopy: true,
		},
		{
			name:       "remove trashes the server copy, without force, and uploads nothing",
			choices:    "remove: " + choiceFile,
			serverCopy: true,
			deletes:    []deleteCall{{ids: []string{choiceServerID}, force: false}},
		},
		{
			name:       "remove without a server copy deletes nothing",
			choices:    "remove: " + choiceFile,
			serverCopy: false,
		},
		{
			name:       "a choice for another file changes nothing",
			choices:    "remove: Takeout:Google Photos/other.jpg",
			serverCopy: true,
			uploads:    1,
			copies:     1,
			deletes:    []deleteCall{{ids: []string{choiceServerID}, force: true}},
			wantID:     "new-id",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			client, a := handleWithChoices(t, tc.choices, tc.serverCopy)

			if len(client.uploads) != tc.uploads {
				t.Errorf("uploads = %v, want %d", client.uploads, tc.uploads)
			}
			if len(client.copies) != tc.copies {
				t.Errorf("metadata copies = %v, want %d", client.copies, tc.copies)
			}
			if len(client.deletes) != len(tc.deletes) {
				t.Fatalf("deletes = %v, want %v", client.deletes, tc.deletes)
			}
			for i, want := range tc.deletes {
				got := client.deletes[i]
				if !slices.Equal(got.ids, want.ids) || got.force != want.force {
					t.Errorf("delete #%d = %v, want %v", i, got, want)
				}
			}
			if a.ID != tc.wantID {
				t.Errorf("asset ID = %q, want %q", a.ID, tc.wantID)
			}
		})
	}
}
