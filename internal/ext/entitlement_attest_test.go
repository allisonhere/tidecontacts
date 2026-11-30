package ext

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const proManifest = "entitlement = \"pro.sales\"\n[[provides]]\nid = \"pro.sales\"\nversion = 1\n[[provides]]\nid = \"pro.reports\"\nversion = 1\n"

func attestScript(answer string) string { return okScript(answer) }

// errorScript answers every request with an extension error.
const errorScript = "read line\nid=$(printf '%s' \"$line\" | sed 's/.*\"request_id\":\"\\([^\"]*\\)\".*/\\1/')\nprintf '{\"api\":1,\"type\":\"response\",\"request_id\":\"%s\",\"ok\":false,\"error\":{\"code\":\"nope\",\"message\":\"no\"}}\\n' \"$id\"\n"

func capAvailable(m *Manager, id string) bool {
	for _, c := range m.Capabilities() {
		if c.ID == id {
			return c.Available
		}
	}
	return false
}

func TestAttestationLetsAnExtensionAnswerForItsOwnCapabilities(t *testing.T) {
	f := newFixture(t)
	f.add("pro-ext", proManifest, attestScript(`{"capabilities":["pro.*"]}`))
	m := f.manager(Options{})
	if err := m.Enable(context.Background(), "pro-ext", true); err != nil {
		t.Fatalf("a licensed extension could not be enabled: %v", err)
	}
	for _, id := range []string{"pro.sales", "pro.reports"} {
		if !capAvailable(m, id) {
			t.Errorf("%s is unavailable although the extension attested it", id)
		}
	}
	d, _ := m.o.Entitlements.Check(context.Background(), "pro.sales")
	if !d.Allowed || d.Source != "extension" {
		t.Errorf("decision = %+v, want allowed by source extension", d)
	}
	// The host's own provider is unchanged: it still says no.
	if base, _ := (CommunityEntitlements{}).Check(context.Background(), "pro.sales"); base.Allowed {
		t.Error("the community provider must not widen")
	}
}

func TestAttestationIsPerCapability(t *testing.T) {
	f := newFixture(t)
	f.add("pro-ext", proManifest, attestScript(`{"capabilities":["pro.sales"]}`))
	m := f.manager(Options{})
	if err := m.Enable(context.Background(), "pro-ext", true); err != nil {
		t.Fatal(err)
	}
	if !capAvailable(m, "pro.sales") || capAvailable(m, "pro.reports") {
		t.Fatalf("only pro.sales was attested: %+v", m.Capabilities())
	}
}

func TestAnExtensionCannotAttestForOthers(t *testing.T) {
	f := newFixture(t)
	f.add("pro-ext", proManifest, attestScript(`{"capabilities":["pro.sales"]}`))
	f.add("rogue-ext", "[[provides]]\nid = \"pro.other\"\nversion = 1\n", attestScript(`{"capabilities":["pro.sales","pro.other","core.contacts"]}`))
	m := f.manager(Options{})
	ctx := context.Background()
	// The rogue extension names a capability it does not provide, and one the
	// host answers itself: neither counts, so it only gets its own.
	if err := m.Enable(ctx, "rogue-ext", true); err != nil {
		t.Fatal(err)
	}
	if _, ok := m.attestedUntil("pro.sales"); ok {
		t.Fatal("an extension attested a capability another extension provides")
	}
	if _, ok := m.attestedUntil("core.contacts"); ok {
		t.Fatal("a non-pro capability was attested")
	}
	if _, ok := m.attestedUntil("pro.other"); !ok {
		t.Fatal("an extension could not attest its own capability")
	}
}

func TestNothingAttestedMeansNotEntitled(t *testing.T) {
	for name, script := range map[string]string{
		"empty answer":     attestScript(`{"capabilities":[]}`),
		"error":            errorScript,
		"unusable answer":  attestScript(`"yes"`),
		"expired":          attestScript(`{"capabilities":["pro.*"],"expires":"2001-01-01T00:00:00Z"}`),
		"bad expiry":       attestScript(`{"capabilities":["pro.*"],"expires":"soon"}`),
		"too many claimed": attestScript(`{"capabilities":[` + strings.TrimSuffix(strings.Repeat(`"pro.x",`, 65), ",") + `]}`),
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.add("pro-ext", proManifest, script)
			m := f.manager(Options{})
			if err := m.Enable(context.Background(), "pro-ext", true); err == nil || !strings.Contains(err.Error(), "entitled") {
				t.Fatalf("enabled without an entitlement: %v", err)
			}
			if capAvailable(m, "pro.sales") {
				t.Fatal("capability available without an entitlement")
			}
		})
	}
}

func TestAttestationEndsWithItsExpiry(t *testing.T) {
	f := newFixture(t)
	exp := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	f.add("pro-ext", proManifest, attestScript(`{"capabilities":["pro.*"],"expires":"`+exp+`"}`))
	m := f.manager(Options{})
	if err := m.Enable(context.Background(), "pro-ext", true); err != nil {
		t.Fatal(err)
	}
	if _, ok := m.attestedUntil("pro.sales"); !ok {
		t.Fatal("attestation missing before its expiry")
	}
	m.attMu.Lock()
	m.att["pro.sales"] = time.Now().Add(-time.Second)
	m.attMu.Unlock()
	if _, ok := m.attestedUntil("pro.sales"); ok {
		t.Fatal("attestation still honoured after its expiry")
	}
}

func TestAChangedExecutableLosesItsAttestation(t *testing.T) {
	f := newFixture(t)
	dir := f.add("pro-ext", proManifest, attestScript(`{"capabilities":["pro.*"]}`))
	m := f.manager(Options{})
	if err := m.Enable(context.Background(), "pro-ext", true); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "run.sh"), []byte("#!/bin/sh\n"+attestScript(`{"capabilities":["pro.*"]}`)+"# changed\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := m.Discover(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, ok := m.attestedUntil("pro.sales"); ok {
		t.Fatal("a changed executable kept the attestation of the one that was approved")
	}
}

func TestFailedRefreshClearsAnEarlierAttestation(t *testing.T) {
	f := newFixture(t)
	dir := f.add("pro-ext", proManifest, attestScript(`{"capabilities":["pro.*"]}`))
	m := f.manager(Options{})
	ctx := context.Background()
	if err := m.Enable(ctx, "pro-ext", true); err != nil {
		t.Fatal(err)
	}
	// The licence is gone: the extension now refuses. Enabling again re-asks.
	if err := os.WriteFile(filepath.Join(dir, "run.sh"), []byte("#!/bin/sh\n"+errorScript), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := m.Enable(ctx, "pro-ext", true); err == nil {
		t.Fatal("still enabled after the extension stopped attesting")
	}
	st, _ := readState(f.st)
	if st.Extensions["pro-ext"].Attested != nil {
		t.Fatal("a stale attestation was kept")
	}
	if _, ok := m.attestedUntil("pro.sales"); ok {
		t.Fatal("a stale attestation is still honoured")
	}
}

func TestAttestationNeedsAnApprovedExecutable(t *testing.T) {
	f := newFixture(t)
	f.add("pro-ext", proManifest, attestScript(`{"capabilities":["pro.*"]}`))
	m := f.manager(Options{})
	// Enabling without approval must not run the program at all.
	if err := m.Enable(context.Background(), "pro-ext", false); err == nil {
		t.Skip("manifest asks for no permissions; approval is not required")
	}
	if st, _ := readState(f.st); st.Extensions["pro-ext"].Attested != nil {
		t.Fatal("the extension was asked before it was approved")
	}
}

func TestDiscoveryNeverAsksTheExtension(t *testing.T) {
	f := newFixture(t)
	marker := filepath.Join(f.root, "ran")
	f.add("pro-ext", proManifest, "touch "+marker+"\n"+attestScript(`{"capabilities":["pro.*"]}`))
	m := f.manager(Options{})
	if err := m.Discover(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("Discover ran extension code")
	}
}

const workspacesManifest = "entitlement = \"pro.workspaces\"\n[[provides]]\nid = \"pro.workspaces\"\nversion = 1\n"

func TestProWorkspacesNeedAnEnabledEntitledProvider(t *testing.T) {
	ctx := context.Background()
	// Nothing installed.
	if newFixture(t).manager(Options{}).ProWorkspaces(ctx) {
		t.Fatal("Professional workspaces offered with no extension")
	}
	// Installed but not enabled.
	f := newFixture(t)
	f.add("pro-ext", workspacesManifest, attestScript(`{"capabilities":["pro.*"]}`))
	m := f.manager(Options{})
	if m.ProWorkspaces(ctx) {
		t.Fatal("offered before the extension was enabled")
	}
	if err := m.Enable(ctx, "pro-ext", true); err != nil {
		t.Fatal(err)
	}
	if !m.ProWorkspaces(ctx) {
		t.Fatal("not offered by an enabled, attested provider")
	}
	if err := m.Disable(ctx, "pro-ext"); err != nil {
		t.Fatal(err)
	}
	if m.ProWorkspaces(ctx) {
		t.Fatal("still offered after the extension was disabled")
	}
	// An extension that provides other pro capabilities does not unlock them.
	g := newFixture(t)
	g.add("pro-ext", proManifest, attestScript(`{"capabilities":["pro.*"]}`))
	other := g.manager(Options{})
	if err := other.Enable(ctx, "pro-ext", true); err != nil {
		t.Fatal(err)
	}
	if other.ProWorkspaces(ctx) {
		t.Fatal("pro.sales alone unlocked the workspaces")
	}
	// Providing the capability is not enough without an attestation for it.
	h := newFixture(t)
	h.add("pro-ext", proManifest+"[[provides]]\nid = \"pro.workspaces\"\nversion = 1\n", attestScript(`{"capabilities":["pro.sales"]}`))
	partial := h.manager(Options{})
	if err := partial.Enable(ctx, "pro-ext", true); err != nil {
		t.Fatal(err)
	}
	if partial.ProWorkspaces(ctx) {
		t.Fatal("offered although the licence did not cover pro.workspaces")
	}
}
