// Copyright (C) 2026 The Syncthing Authors.
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package model

import (
	"testing"
	"time"
)

// What the watcher asks to scan while the folder is in error must be found once
// the folder works again, without anything asking for it a second time.
func TestFailedScanIsMadeUpFor(t *testing.T) {
	m, f := setupSendReceiveFolder(t)
	ffs := f.Filesystem()
	f.scanTimer.Stop()

	marker := f.MarkerName
	must(t, ffs.RemoveAll(marker))
	writeFile(t, ffs, "missed", []byte("data"))
	if err := f.scanSubdirs(t.Context(), []string{"missed"}); err == nil {
		t.Fatal("expected the scan to fail without the folder marker")
	}
	f.scanInterval = 10 * time.Millisecond
	must(t, ffs.Mkdir(marker, 0o755))
	if err := f.scanSubdirs(t.Context(), []string{"other"}); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := m.CurrentFolderFile(f.ID, "missed"); err != nil || ok {
		t.Fatal("the file should not be known yet", err)
	}
	if !f.scanTimer.Stop() {
		t.Fatal("no full scan is planned after the failed one")
	}
	must(t, f.scanTimerFired(t.Context()))
	if _, ok, err := m.CurrentFolderFile(f.ID, "missed"); err != nil || !ok {
		t.Fatal("the full scan did not find the file", err)
	}
}
