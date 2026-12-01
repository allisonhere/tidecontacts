package cli

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/allisonhere/tidecontacts/internal/update"
	"github.com/allisonhere/tidecontacts/internal/version"
)

type cliFakeUpdater struct {
	check                       update.CheckResult
	checkErr, downloadErr       error
	install                     update.InstallResult
	checks, downloads, installs int
}

func (f *cliFakeUpdater) Check(string) (update.CheckResult, error) {
	f.checks++
	return f.check, f.checkErr
}
func (f *cliFakeUpdater) Download(update.ReleaseInfo) (update.DownloadedAsset, error) {
	f.downloads++
	return update.DownloadedAsset{BinaryPath: "/tmp/staged"}, f.downloadErr
}
func (f *cliFakeUpdater) Install(update.DownloadedAsset, string) (update.InstallResult, error) {
	f.installs++
	return f.install, nil
}

func useUpdater(t *testing.T, f *cliFakeUpdater, current string) {
	t.Helper()
	oldUpdater, oldVersion := newUpdater, version.Version
	newUpdater = func() releaseUpdater { return f }
	version.Version = current
	t.Cleanup(func() { newUpdater, version.Version = oldUpdater, oldVersion })
}

func newer() update.CheckResult {
	return update.CheckResult{Available: true, Latest: update.ReleaseInfo{Version: "v1.1.0", Summary: "Flow view", PublishedAt: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)}}
}

func updateData(t *testing.T, r reply) updateReport {
	t.Helper()
	var out updateReport
	if err := json.Unmarshal(r.Data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestUpdateCheckReportsWithoutChangingAnything(t *testing.T) {
	h := setup(t)
	f := &cliFakeUpdater{check: newer()}
	useUpdater(t, f, "v1.0.0")
	for _, args := range [][]string{{"update"}, {"update", "check"}} {
		got := updateData(t, h.run(0, "", args...))
		if !got.Release || got.Current != "v1.0.0" || got.Latest != "v1.1.0" || !got.Available || got.Updated || got.Published != "2026-12-01T00:00:00Z" {
			t.Fatalf("%v = %+v", args, got)
		}
	}
	if f.downloads != 0 || f.installs != 0 {
		t.Fatal("check downloaded or installed")
	}
}

func TestUpdateInstallNeedsYesAndReplacesOnlyWhenNewer(t *testing.T) {
	h := setup(t)
	f := &cliFakeUpdater{check: newer(), install: update.InstallResult{Version: "v1.1.0", ExecutablePath: "/home/u/.local/bin/tidecontacts", Restartable: true}}
	useUpdater(t, f, "v1.0.0")
	h.run(2, "", "update", "install")
	if f.checks != 0 || f.installs != 0 {
		t.Fatal("update install without --yes reached the network or the disk")
	}
	got := updateData(t, h.run(0, "", "update", "install", "--yes"))
	if !got.Updated || got.InstalledAt != "/home/u/.local/bin/tidecontacts" || !got.RestartRequired || f.downloads != 1 || f.installs != 1 {
		t.Fatalf("install = %+v (downloads %d installs %d)", got, f.downloads, f.installs)
	}
	// Already current: nothing is downloaded.
	f2 := &cliFakeUpdater{check: update.CheckResult{Latest: update.ReleaseInfo{Version: "v1.0.0"}}}
	useUpdater(t, f2, "v1.0.0")
	got = updateData(t, h.run(0, "", "update", "install", "--yes"))
	if got.Updated || got.Available || f2.downloads != 0 {
		t.Fatalf("up to date = %+v", got)
	}
}

func TestUpdateFailuresAreStructuredAndBadInputIsRefused(t *testing.T) {
	h := setup(t)
	useUpdater(t, &cliFakeUpdater{checkErr: errors.New("HTTP 403")}, "v1.0.0")
	h.run(1, "", "update", "check")
	useUpdater(t, &cliFakeUpdater{check: newer(), downloadErr: errors.New("checksum mismatch")}, "v1.0.0")
	h.run(1, "", "update", "install", "--yes")
	h.run(2, "", "update", "frobnicate")
	h.run(2, "", "update", "check", "extra")
}

func TestUpdateOnADevelopmentBuildIsNotAnError(t *testing.T) {
	h := setup(t)
	f := &cliFakeUpdater{check: newer()}
	useUpdater(t, f, "dev")
	got := updateData(t, h.run(0, "", "update", "check"))
	if got.Release || got.Current != "dev" || got.Available || f.checks != 0 {
		t.Fatalf("dev build = %+v, checks %d", got, f.checks)
	}
}
