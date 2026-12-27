// Copyright (C) 2026 The Syncthing Authors.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at http://mozilla.org/MPL/2.0/.

//go:build darwin && !kqueue && cgo && !ios

package fs

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/syncthing/notify"
)

// excludeFromWatch has macOS not report changes in the directories that
// STWATCHEXCLUDE names (absolute paths, separated by colons), if the ignore
// patterns leave all of them out: a build in one of them can cause so many
// events that macOS drops some, and then the whole folder has to be scanned.
func excludeFromWatch(watchPath string, ignored func(string) bool) {
	root := strings.TrimSuffix(watchPath, "/...")
	var paths []string
	for _, path := range filepath.SplitList(os.Getenv("STWATCHEXCLUDE")) {
		path = filepath.Clean(path)
		if !strings.HasPrefix(path, root+"/") {
			continue
		}
		if !ignored(path) {
			l.Debugln("Watch: Not excluding, as it is not ignored:", path)
			continue
		}
		paths = append(paths, path)
	}
	notify.SetExclusionPaths(root, paths)
}
