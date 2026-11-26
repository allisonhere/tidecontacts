package webapp

import (
	"fmt"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/allisonhere/tidecontacts/internal/domain"
	"github.com/allisonhere/tidecontacts/internal/storage/sqlite"
)

// BenchmarkWebLargeProfile measures the API against 10,000 contacts, 10,000
// tasks and 10,000 activities. Seeding takes a few seconds, so it only runs with
// -bench. Each result is one complete HTTP request through the handler.
func BenchmarkWebLargeProfile(b *testing.B) {
	ctx := b.Context()
	store, err := sqlite.Open(ctx, filepath.Join(b.TempDir(), "contacts.db"))
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { _ = store.Close() })
	const n = 10000
	var firstPerson string
	for start := 0; start < n; start += 500 {
		batch := make([]domain.Contact, 0, 500)
		for i := start; i < start+500; i++ {
			c := domain.NewContact("person")
			c.DisplayName = fmt.Sprintf("Person %05d Example", i)
			c.Tags = []string{"bench"}
			batch = append(batch, c)
		}
		saved, err := store.SaveContacts(ctx, batch, "seed")
		if err != nil {
			b.Fatal(err)
		}
		if firstPerson == "" {
			firstPerson = saved[0].ID
		}
	}
	now := time.Now()
	for i := 0; i < n; i++ {
		task := domain.Task{Title: fmt.Sprintf("Task %05d", i), Status: "next", Due: now.AddDate(0, 0, i%90-30).Format(time.DateOnly), Entities: []domain.Ref{{ID: firstPerson}}}
		if _, err := store.SaveTask(ctx, task); err != nil {
			b.Fatal(err)
		}
		activity := domain.Activity{Type: "note", Title: fmt.Sprintf("Note %05d", i), OccurredAt: now.Add(-time.Duration(i) * time.Hour), Entities: []domain.Ref{{ID: firstPerson}}}
		if _, err := store.SaveActivity(ctx, activity); err != nil {
			b.Fatal(err)
		}
	}
	h := New(store, false, fixtureHost, fixtureToken, nil)
	for _, tc := range []struct{ name, path string }{
		{"people first page", "people?limit=25"},
		{"people search", "people?limit=25&q=Person+04217"},
		{"person dossier (10,000 linked tasks and activities)", "people/" + firstPerson},
		{"tasks open view", "tasks?limit=25&view=open"},
		{"tasks overdue view", "tasks?limit=25&view=overdue"},
		{"activities first page", "activities?limit=25"},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				r := webRequest(http.MethodGet, "/api/v1/"+tc.path, "")
				r.Header.Set("Authorization", "Bearer "+fixtureToken)
				if out := webSend(h, r); out.Code != 200 {
					b.Fatalf("%s = %d %s", tc.path, out.Code, out.Body)
				}
			}
		})
	}
}
