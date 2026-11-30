// Package domain contains terminal-independent application vocabulary.
package domain

type Workspace struct{ ID, Name, Description string }

func Workspaces() []Workspace {
	return []Workspace{
		{"people", "People", "Contact profiles, methods, notes and each person's CRM dossier."},
		{"organizations", "Organizations", "Companies, teams and their members."},
		{"relationships", "Relationships", "Explore how people, organizations and projects connect."},
		{"activities", "Activities", "A timeline of calls, meetings, notes and other recorded interactions."},
		{"tasks", "Tasks", "Tasks, commitments, recurrence and reminders."},
		{"projects", "Projects", "Lightweight projects with people, tasks, milestones and notes."},
		{"pipelines", "Pipelines", "Optional multi-stage pipelines for any process you track."},
		{"insights", "Insights", "People Inbox, Relationship Radar, smart collections and reminders."},
	}
}

// CommunityWorkspaces is how many leading workspaces ship without
// TideContacts Professional: People, Organizations and Relationships. The rest
// (Activities, Tasks, Projects, Pipelines, Insights) keep their numbers 4–8 and
// appear when Professional provides and is entitled to ProWorkspacesCapability.
// Hiding a workspace removes its tab, key and menu entry only; the records,
// CLI and MCP resources behind it are unchanged.
const CommunityWorkspaces = 3

// ProWorkspacesCapability is the capability an extension provides to show
// workspaces 4–8.
const ProWorkspacesCapability = "pro.workspaces"

// VisibleWorkspaces lists the workspaces to offer, in their fixed order. Indexes
// into the result equal indexes into Workspaces.
func VisibleWorkspaces(pro bool) []Workspace {
	all := Workspaces()
	if pro {
		return all
	}
	return all[:CommunityWorkspaces]
}

// WorkspaceVisible reports whether the workspace at index is offered.
func WorkspaceVisible(index int, pro bool) bool {
	return index >= 0 && index < len(VisibleWorkspaces(pro))
}

func WorkspaceIndex(id string) int {
	for i, w := range Workspaces() {
		if w.ID == id {
			return i
		}
	}
	return -1
}
