package upload

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/simulot/immich-go/internal/assets"
)

// reviewChoices holds the choices made on the review page (--review-choices):
//   - "keep-server: <file>": keep the server version even when the local file is bigger
//   - "keep-both: <file>": upload the local file as a new asset instead of replacing, or being
//     skipped for, a same-name copy (on the server or elsewhere in the source): both are kept
//   - "skip: <file>": don't upload the local file (the server isn't touched)
//   - "remove: <file>": don't upload the local file, and move the server copy it matches to the trash
//
// A line without a prefix means "keep-server". Files are written as in the log:
// "<source>:<path>", e.g. "Takeout:Google Photos/IMG_1.JPG". An entry without the
// "<source>:" prefix matches the path in any source.
type reviewChoices struct {
	keepServer fileSet
	keepBoth   fileSet
	skip       fileSet
	remove     fileSet
}

type fileSet map[string]struct{}

func loadReviewChoices(fileName string) (reviewChoices, error) {
	f, err := os.Open(fileName)
	if err != nil {
		return reviewChoices{}, fmt.Errorf("can't read the --review-choices file: %w", err)
	}
	defer f.Close()
	return parseReviewChoices(f)
}

func parseReviewChoices(r io.Reader) (reviewChoices, error) {
	c := reviewChoices{keepServer: fileSet{}, keepBoth: fileSet{}, skip: fileSet{}, remove: fileSet{}}
	s := bufio.NewScanner(r)
	for n := 1; s.Scan(); n++ {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		switch {
		case strings.HasPrefix(line, "keep-server:"):
			c.keepServer[strings.TrimSpace(strings.TrimPrefix(line, "keep-server:"))] = struct{}{}
		case strings.HasPrefix(line, "keep-both:"):
			c.keepBoth[strings.TrimSpace(strings.TrimPrefix(line, "keep-both:"))] = struct{}{}
		case strings.HasPrefix(line, "skip:"):
			c.skip[strings.TrimSpace(strings.TrimPrefix(line, "skip:"))] = struct{}{}
		case strings.HasPrefix(line, "remove:"):
			c.remove[strings.TrimSpace(strings.TrimPrefix(line, "remove:"))] = struct{}{}
		default:
			c.keepServer[line] = struct{}{}
		}
	}
	if err := s.Err(); err != nil {
		return c, err
	}
	seen := map[string]string{}
	for kind, set := range map[string]fileSet{"keep-server": c.keepServer, "keep-both": c.keepBoth, "skip": c.skip, "remove": c.remove} {
		for f := range set {
			if prev, ok := seen[f]; ok {
				return c, fmt.Errorf("--review-choices: %q is listed both as %s and %s", f, prev, kind)
			}
			seen[f] = kind
		}
	}
	return c, nil
}

func (s fileSet) has(a *assets.Asset) bool {
	if len(s) == 0 {
		return false
	}
	if _, ok := s[a.File.FullName()]; ok {
		return true
	}
	_, ok := s[a.File.Name()]
	return ok
}

// keepsServer reports whether the server version of the asset must be kept.
func (c reviewChoices) keepsServer(a *assets.Asset) bool { return c.keepServer.has(a) }

// keepsBoth reports whether the asset must be uploaded as a new asset, keeping its same-name copy.
func (c reviewChoices) keepsBoth(a *assets.Asset) bool { return c.keepBoth.has(a) }

// skips reports whether the asset must not be uploaded (the server isn't touched).
func (c reviewChoices) skips(a *assets.Asset) bool { return c.skip.has(a) }

// removes reports whether the asset must be removed: not uploaded, and its server copy trashed.
func (c reviewChoices) removes(a *assets.Asset) bool { return c.remove.has(a) }
