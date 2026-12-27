//go:build darwin && !kqueue && cgo && !ios

package notify

import (
	"strings"
	"sync"
)

// maxExclusionPaths is how many paths a stream of FSEvents can leave out.
const maxExclusionPaths = 8

var exclusions struct {
	sync.Mutex
	byRoot map[string][]string
}

// SetExclusionPaths sets the directories below root that watches of root
// started from now on report nothing of. Only the first 8 are used.
func SetExclusionPaths(root string, paths []string) {
	exclusions.Lock()
	defer exclusions.Unlock()
	if exclusions.byRoot == nil {
		exclusions.byRoot = make(map[string][]string)
	}
	exclusions.byRoot[root] = paths
}

func exclusionPaths(root string) []string {
	exclusions.Lock()
	defer exclusions.Unlock()
	var out []string
	for _, p := range exclusions.byRoot[root] {
		if strings.HasPrefix(p, root+"/") && len(out) < maxExclusionPaths {
			out = append(out, p)
		}
	}
	return out
}
