package upload

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/simulot/immich-go/internal/assets"
	"github.com/simulot/immich-go/internal/fshelper"
)

type namedFS struct {
	fstest.MapFS
	name string
}

func (n namedFS) Name() string { return n.name }

func TestReviewChoices(t *testing.T) {
	c, err := parseReviewChoices(strings.NewReader(`
# exported from the review page
keep-server: Takeout:Google Photos/Archive/IMG_3105.PNG
Google Photos/Photos from 2014/IMG_0231.JPG
remove: Takeout:Google Photos/Photos from 2015/IMG_0092.JPG
remove:   Takeout:Google Photos/Photos from 2015/IMG_0092(1).JPG
skip: Takeout:Google Photos/Photos from 2019/IMG_4805.JPG
keep-both: Takeout:Google Photos/Photos from 2022/IMG_4696.JPG
`))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.keepServer) != 2 || len(c.remove) != 2 || len(c.skip) != 1 {
		t.Fatalf("expected 2 keep-server, 2 remove and 1 skip entries, got %d, %d and %d", len(c.keepServer), len(c.remove), len(c.skip))
	}
	skipped := &assets.Asset{File: fshelper.FSName(namedFS{name: "Takeout"}, "Google Photos/Photos from 2019/IMG_4805.JPG")}
	if !c.skips(skipped) || c.removes(skipped) || c.keepsServer(skipped) || c.keepsBoth(skipped) {
		t.Error("IMG_4805.JPG must only be skipped")
	}
	both := &assets.Asset{File: fshelper.FSName(namedFS{name: "Takeout"}, "Google Photos/Photos from 2022/IMG_4696.JPG")}
	if !c.keepsBoth(both) || c.skips(both) || c.removes(both) || c.keepsServer(both) {
		t.Error("IMG_4696.JPG must only be keep-both")
	}

	var takeout fs.FS = namedFS{name: "Takeout"}
	var other fs.FS = namedFS{name: "Other"}
	tests := []struct {
		fsys      fs.FS
		name      string
		keep, rmv bool
	}{
		{takeout, "Google Photos/Archive/IMG_3105.PNG", true, false},             // prefixed keep-server
		{other, "Google Photos/Archive/IMG_3105.PNG", false, false},              // same path, other source
		{other, "Google Photos/Photos from 2014/IMG_0231.JPG", true, false},      // bare line, no source prefix
		{takeout, "Google Photos/Photos from 2015/IMG_0092.JPG", false, true},    // remove
		{takeout, "Google Photos/Photos from 2015/IMG_0092(1).JPG", false, true}, // remove, extra spaces
		{takeout, "Google Photos/Archive/IMG_9999.PNG", false, false},            // not listed
		{takeout, "Google Photos/Photos from 2014/img_0231.jpg", false, false},   // case-sensitive
	}
	for _, tc := range tests {
		a := &assets.Asset{File: fshelper.FSName(tc.fsys, tc.name)}
		if got := c.keepsServer(a); got != tc.keep {
			t.Errorf("keepsServer(%s) = %v, want %v", a.File.FullName(), got, tc.keep)
		}
		if got := c.removes(a); got != tc.rmv {
			t.Errorf("removes(%s) = %v, want %v", a.File.FullName(), got, tc.rmv)
		}
	}

	var empty reviewChoices
	a := &assets.Asset{File: fshelper.FSName(takeout, "x.jpg")}
	if empty.keepsServer(a) || empty.removes(a) {
		t.Error("empty choices must not match anything")
	}

	for _, conflict := range []string{"keep-server: a.jpg\nremove: a.jpg\n", "skip: a.jpg\nremove: a.jpg\n", "a.jpg\nskip: a.jpg\n", "keep-both: a.jpg\nkeep-server: a.jpg\n"} {
		if _, err := parseReviewChoices(strings.NewReader(conflict)); err == nil {
			t.Errorf("a file listed twice must be an error: %q", conflict)
		}
	}
}
