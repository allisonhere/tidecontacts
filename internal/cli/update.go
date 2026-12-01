package cli

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"time"

	"github.com/allisonhere/tidecontacts/internal/update"
	"github.com/allisonhere/tidecontacts/internal/version"
)

// newUpdater is replaced in tests so no command ever reaches GitHub from a test.
var newUpdater = func() releaseUpdater { return update.New() }

type releaseUpdater interface {
	Check(current string) (update.CheckResult, error)
	Download(update.ReleaseInfo) (update.DownloadedAsset, error)
	Install(update.DownloadedAsset, string) (update.InstallResult, error)
}

type updateReport struct {
	Current   string `json:"current"`
	Latest    string `json:"latest,omitempty"`
	Available bool   `json:"available"`
	Published string `json:"published,omitempty"`
	Summary   string `json:"summary,omitempty"`
	// Release is false for a development build, which has nothing to compare.
	Release bool `json:"release"`
	// ManagedBy names the package that owns this binary; such a binary is never
	// replaced in place and Command is the package's own upgrade command.
	ManagedBy string `json:"managed_by,omitempty"`
	Command   string `json:"command,omitempty"`
	// Installed fields appear after "update install".
	Updated         bool   `json:"updated,omitempty"`
	InstalledAt     string `json:"installed_at,omitempty"`
	RestartRequired bool   `json:"restart_required,omitempty"`
	ShadowedPath    string `json:"shadowed_path,omitempty"`
	ShadowedCommand string `json:"shadowed_command,omitempty"`
}

// runUpdateCommand implements "update check" (the default) and "update install --yes".
// It is the only CLI command that uses the network, and it contacts github.com only.
func runUpdateCommand(ctx context.Context, pos []string, o options, out io.Writer) error {
	action := "check"
	if len(pos) == 2 {
		action = pos[1]
	}
	if len(pos) > 2 || action != "check" && action != "install" {
		return usage("use update check or update install --yes")
	}
	if action == "install" && !o.yes {
		return usage("update install replaces the running program; add --yes to confirm")
	}
	current := version.Current()
	report := updateReport{Current: current, Release: version.IsRelease(current)}
	if !report.Release {
		return json.NewEncoder(out).Encode(envelope{Version: 1, Data: report})
	}
	u := newUpdater()
	res, err := runWithContext(ctx, func() (update.CheckResult, error) { return u.Check(current) })
	if err != nil {
		return fail(1, "update_check_failed", err.Error())
	}
	report.Latest, report.Available = res.Latest.Version, res.Available
	report.Summary = res.Latest.Summary
	if !res.Latest.PublishedAt.IsZero() {
		report.Published = res.Latest.PublishedAt.UTC().Format(time.RFC3339)
	}
	if owner, ok := update.OwningPackageInstall(); ok {
		report.ManagedBy, report.Command = owner.Manager+":"+owner.Package, owner.UpdateCommand()
	}
	if action == "check" || !res.Available || report.ManagedBy != "" {
		return json.NewEncoder(out).Encode(envelope{Version: 1, Data: report})
	}
	exe, err := os.Executable()
	if err != nil {
		return fail(1, "update_failed", err.Error())
	}
	asset, err := runWithContext(ctx, func() (update.DownloadedAsset, error) { return u.Download(res.Latest) })
	if err != nil {
		return fail(1, "update_failed", err.Error())
	}
	installed, err := u.Install(asset, exe)
	if err != nil {
		return fail(1, "update_failed", err.Error())
	}
	if installed.RequiresManual {
		report.Command = installed.ManualCommand
		return json.NewEncoder(out).Encode(envelope{Version: 1, Data: report})
	}
	report.Updated, report.InstalledAt, report.RestartRequired = true, installed.ExecutablePath, installed.Restartable
	report.ShadowedPath, report.ShadowedCommand = installed.ShadowedPath, installed.ShadowedCommand
	return json.NewEncoder(out).Encode(envelope{Version: 1, Data: report})
}

// runWithContext lets a cancelled context end the wait; the HTTP calls inside
// the updater have their own timeouts, so the abandoned goroutine ends soon after.
func runWithContext[T any](ctx context.Context, f func() (T, error)) (T, error) {
	type result struct {
		v   T
		err error
	}
	ch := make(chan result, 1)
	go func() { v, err := f(); ch <- result{v, err} }()
	select {
	case r := <-ch:
		return r.v, r.err
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err()
	}
}
