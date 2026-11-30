package domain

import "testing"

func TestCommunityOffersThreeWorkspacesAndProKeepsTheirNumbers(t *testing.T) {
	community, pro := VisibleWorkspaces(false), VisibleWorkspaces(true)
	want := []string{"people", "organizations", "relationships"}
	if len(community) != len(want) {
		t.Fatalf("community workspaces = %+v", community)
	}
	for i, id := range want {
		if community[i].ID != id {
			t.Fatalf("community[%d] = %s, want %s", i, community[i].ID, id)
		}
	}
	all := []string{"people", "organizations", "relationships", "activities", "tasks", "projects", "pipelines", "insights"}
	if len(pro) != len(all) {
		t.Fatalf("pro workspaces = %+v", pro)
	}
	for i, id := range all {
		if pro[i].ID != id || WorkspaceIndex(id) != i {
			t.Fatalf("workspace %d = %s (index %d), want %s", i+1, pro[i].ID, WorkspaceIndex(id), id)
		}
	}
	for i := range all {
		if got := WorkspaceVisible(i, false); got != (i < 3) {
			t.Fatalf("WorkspaceVisible(%d, false) = %v", i, got)
		}
		if !WorkspaceVisible(i, true) {
			t.Fatalf("WorkspaceVisible(%d, true) = false", i)
		}
	}
	if WorkspaceVisible(-1, true) || WorkspaceVisible(8, true) {
		t.Fatal("out-of-range index reported visible")
	}
}
