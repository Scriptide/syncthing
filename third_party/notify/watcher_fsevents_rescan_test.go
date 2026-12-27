//go:build darwin && !kqueue && cgo && !ios

package notify

import "testing"

func TestDispatchPassesOnDroppedEvents(t *testing.T) {
	for _, tc := range []struct{ path, want string }{
		{"/a/b", "/a/b"}, {"/a/b/", "/a/b"}, {"/a/b/c/d", "/a/b/c/d"},
		{"/", "/a/b"}, {"/a", "/a/b"}, {"/a/bc", ""}, {"/x", ""},
	} {
		c := make(chan EventInfo, 4)
		w := &watch{prev: map[string]uint32{}, c: c, path: "/a/b", events: uint32(Create | FSEventsMustScanSubDirs), isrec: 1, flushed: true}
		w.Dispatch([]FSEvent{{Path: tc.path, Flags: uint32(FSEventsMustScanSubDirs | FSEventsUserDropped)}})
		got := ""
		if len(c) > 0 {
			got = (<-c).Path()
		}
		if got != tc.want || len(c) != 0 {
			t.Errorf("%s: got %q, want %q", tc.path, got, tc.want)
		}
	}
}
