package webapp

import (
	"net/http"
	"testing"

	"github.com/allisonhere/tidecontacts/internal/domain"
)

func TestWebTaskReopenIsRevisionBound(t *testing.T) {
	_, h := webFixture(t, nil)
	task := webCreate[domain.Task](t, h, "tasks", wireFields{"title": "Reopen me"})
	path := "tasks/" + task.ID
	done := webDecode[domain.Task](t, webCall(t, h, http.MethodPost, path+"/complete", wireFields{"revision": task.Revision}, 200, ""))
	if done.Status != "completed" {
		t.Fatalf("status = %q after completion", done.Status)
	}
	webCall(t, h, http.MethodPost, path+"/reopen", wireFields{}, 400, "invalid_input")
	webCall(t, h, http.MethodPost, path+"/reopen", wireFields{"revision": task.Revision}, 409, "revision_conflict")
	open := webDecode[domain.Task](t, webCall(t, h, http.MethodPost, path+"/reopen", wireFields{"revision": done.Revision}, 200, ""))
	if !open.Open() || open.Revision <= done.Revision {
		t.Fatalf("reopened task = %+v; want an active task with a newer revision", open)
	}
	webCall(t, h, http.MethodPost, path+"/reopen", wireFields{"revision": done.Revision}, 409, "revision_conflict")
	webCall(t, h, http.MethodPost, "tasks/not-a-task/reopen", wireFields{"revision": 1}, 404, "not_found")
}
