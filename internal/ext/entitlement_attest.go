package ext

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Entitlement attestation lets the extension that provides a "pro." capability
// answer for it.
//
// The Community host has no licence format and no key, so it cannot decide a
// commercial entitlement itself. When the user enables an extension (an
// explicit action, after approving the exact executable), the host asks that
// executable once, with the host method entitlement.status, which of its own
// "pro." capabilities it will honour and until when. The answer is stored in
// the host's state file and used by the entitlement provider until it expires
// or the executable changes.
//
// This is a statement by the extension, not a licence check by the host. The
// extension remains responsible for enforcing its licence on every request;
// the host only stops getting in the way of an extension that says it is
// licensed. Discovery still never runs extension code: only Enable does.

const (
	methodEntitlementStatus = "entitlement.status"
	attestTimeout           = 5 * time.Second
	maxAttestedInput        = 64
	// wildcardPro stands for every "pro." capability the extension provides.
	wildcardPro = "pro.*"
)

// Attestation is the stored answer of an extension's entitlement.status.
type Attestation struct {
	// Capabilities are "pro." ids the extension provides and said it honours.
	Capabilities []string `json:"capabilities"`
	// Expires is RFC 3339; empty means the extension named no end.
	Expires string `json:"expires,omitempty"`
	// ExecSHA256 ties the answer to the executable that gave it.
	ExecSHA256 string `json:"executable_sha256"`
	CheckedAt  string `json:"checked_at"`
}

// proProvided lists the "pro." capability ids a manifest provides.
func proProvided(man Manifest) []string {
	var ids []string
	for _, p := range man.Provides {
		if strings.HasPrefix(p.ID, "pro.") {
			ids = append(ids, p.ID)
		}
	}
	return ids
}

// resolveAttested keeps only what an extension may attest: ids it provides
// itself. "pro.*" stands for all of them. Anything else, including capabilities
// of other extensions, is ignored.
func resolveAttested(man Manifest, claimed []string) []string {
	provided := proProvided(man)
	set := map[string]bool{}
	for _, c := range claimed {
		if c == wildcardPro {
			for _, id := range provided {
				set[id] = true
			}
			continue
		}
		for _, id := range provided {
			if c == id {
				set[id] = true
			}
		}
	}
	out := make([]string, 0, len(set))
	for id := range set {
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

// attestedEntitlements adds attestations to a base provider. The base decision
// can only be widened for a "pro." capability, and only by the extension that
// provides it.
type attestedEntitlements struct {
	base EntitlementProvider
	m    *Manager
}

// Check implements EntitlementProvider.
func (a attestedEntitlements) Check(ctx context.Context, capability string) (EntitlementDecision, error) {
	d, err := a.base.Check(ctx, capability)
	if err != nil || d.Allowed || !strings.HasPrefix(capability, "pro.") {
		return d, err
	}
	if exp, ok := a.m.attestedUntil(capability); ok {
		out := EntitlementDecision{
			Capability: capability,
			Allowed:    true,
			Source:     "extension",
			Reason:     "attested by the extension that provides it; the extension enforces its own licence",
		}
		if !exp.IsZero() {
			out.ExpiresAt = exp.UTC().Format(time.RFC3339)
		}
		return out, nil
	}
	return d, nil
}

// attestedUntil reports whether an unexpired attestation covers capability and
// when it ends (zero for no end).
func (m *Manager) attestedUntil(capability string) (time.Time, bool) {
	m.attMu.RLock()
	defer m.attMu.RUnlock()
	exp, ok := m.att[capability]
	if !ok {
		return time.Time{}, false
	}
	if !exp.IsZero() && !time.Now().Before(exp) {
		return time.Time{}, false
	}
	return exp, true
}

// loadAttestedLocked makes r's stored attestation visible to the entitlement
// provider. It applies only to an approved executable that still matches the
// one that answered.
func (m *Manager) loadAttestedLocked(r *record) {
	a := r.entry.Attested
	if a == nil || !r.entry.Enabled || a.ExecSHA256 == "" || a.ExecSHA256 != r.execSHA {
		return
	}
	var exp time.Time
	if a.Expires != "" {
		t, err := time.Parse(time.RFC3339, a.Expires)
		if err != nil {
			return
		}
		exp = t
	}
	m.attMu.Lock()
	defer m.attMu.Unlock()
	for _, c := range resolveAttested(r.m, a.Capabilities) {
		m.att[c] = exp
	}
}

// refreshAttestation asks an extension, once, which of its "pro." capabilities
// it honours and stores the answer. It runs only the executable the user has
// approved, with no host calls available, and is called from Enable only.
func (m *Manager) refreshAttestation(ctx context.Context, id string) error {
	m.mu.Lock()
	r, ok := m.recs[id]
	if !ok {
		m.mu.Unlock()
		return &ProtocolError{CodeNotFound, fmt.Sprintf("no extension %q", id)}
	}
	if len(proProvided(r.m)) == 0 || r.execPath == "" {
		m.mu.Unlock()
		return nil
	}
	sum, err := fileSHA256(r.execPath)
	if err != nil {
		m.mu.Unlock()
		return err
	}
	man, dir, cmd := r.m, r.dir, r.m.Command
	var opt InvokeOptions
	if man.Storage.SQL {
		opt.DataDir = filepath.Join(m.dataRoot(), id)
	}
	m.mu.Unlock()

	// A failed or unusable answer clears the old one: when the extension cannot
	// say it is licensed, the host must not keep saying so for it.
	deny := func(err error) error {
		_ = m.update(id, func(e *stateEntry) { e.Attested = nil })
		return err
	}
	res, err := InvokeOpts(ctx, dir, cmd, id, methodEntitlementStatus, struct{}{}, min(m.o.Timeout, attestTimeout), noHostCalls, opt)
	if err != nil {
		return deny(err)
	}
	var ans struct {
		Capabilities []string `json:"capabilities"`
		Expires      string   `json:"expires"`
	}
	if err := json.Unmarshal(res.Data, &ans); err != nil || len(ans.Capabilities) > maxAttestedInput {
		return deny(fmt.Errorf("extension %s: unusable %s answer", id, methodEntitlementStatus))
	}
	if ans.Expires != "" {
		if _, err := time.Parse(time.RFC3339, ans.Expires); err != nil {
			return deny(fmt.Errorf("extension %s: %s expires is not RFC 3339", id, methodEntitlementStatus))
		}
	}
	att := &Attestation{
		Capabilities: resolveAttested(man, ans.Capabilities),
		Expires:      ans.Expires,
		ExecSHA256:   sum,
		CheckedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	return m.update(id, func(e *stateEntry) { e.Attested = att })
}

// noHostCalls refuses every host call: entitlement.status must be answerable
// from the extension's own files.
func noHostCalls(context.Context, string, json.RawMessage) (any, *ProtocolError) {
	return nil, &ProtocolError{CodePermissionDenied, "host calls are not available during " + methodEntitlementStatus}
}
