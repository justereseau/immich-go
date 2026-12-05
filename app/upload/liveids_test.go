package upload

import (
	"reflect"
	"testing"

	"github.com/simulot/immich-go/internal/assets"
)

// IDs sent to the server for albums and tags must not include empty IDs (assets not uploaded)
// nor IDs of server assets replaced, and deleted, during the run.
func TestLiveIDs(t *testing.T) {
	uc := &UpCmd{assetIndex: newAssetIndex()}
	live := &assets.Asset{ID: "11111111-1111-4111-8111-111111111111"}
	replaced := &assets.Asset{ID: "22222222-2222-4222-8222-222222222222", Trashed: true}
	uc.assetIndex.immichAssets.Store(live.ID, live)
	uc.assetIndex.immichAssets.Store(replaced.ID, replaced)

	unknown := "44444444-4444-4444-8444-444444444444"
	got := uc.liveIDs([]string{live.ID, "", replaced.ID, unknown})
	want := []string{live.ID, unknown}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("liveIDs = %v, want %v", got, want)
	}
}
