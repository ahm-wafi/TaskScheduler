package tests

import (
	"net/http"
	"testing"
	"time"

	"backend/internal/app/rest_api/database"
	"backend/internal/app/rest_api/models"

	"github.com/google/uuid"
)

// The API checks events itself, so a request that skips the app's forms gets a
// clear 400 instead of a database error or an event that can't be shown.
func TestEventChecks(t *testing.T) {
	u := newUser(t, "events")
	start := time.Now().Add(24 * time.Hour).UTC().Truncate(time.Minute)
	at := func(d time.Duration) string { return start.Add(d).Format(time.RFC3339) }

	// meeting returns a valid meeting with the given fields changed (nil leaves a field out).
	meeting := func(changes map[string]any) map[string]any {
		m := map[string]any{
			"title": "Design review", "event_type": "meeting", "color": "#228B22",
			"start_time": at(0), "end_time": at(time.Hour), "duration_seconds": 3600,
		}
		for k, v := range changes {
			if v == nil {
				delete(m, k)
			} else {
				m[k] = v
			}
		}
		return m
	}
	add := func(body map[string]any) resp { return call(t, "POST", "/events", u.Token, u.DefaultWS, body) }
	update := func(id string, body map[string]any) resp {
		return call(t, "PUT", "/events/"+id, u.Token, u.DefaultWS, body)
	}
	count := func() int64 {
		var n int64
		database.DB.Model(&models.Event{}).Where("workspace_id = ?", u.DefaultWS).Count(&n)
		return n
	}

	t.Run("adds the tasks and meetings the app sends", func(t *testing.T) {
		expect(t, add(map[string]any{"title": "Write report", "event_type": "task"}), http.StatusCreated)
		expect(t, add(map[string]any{"title": "Timed task", "status": "ongoing", "event_type": "task",
			"duration_seconds": 1500, "end_time": at(25 * time.Minute)}), http.StatusCreated)
		r := add(meeting(map[string]any{"title": "  Design review  "}))
		expect(t, r, http.StatusCreated)
		if str(r.Body, "title") != "Design review" || str(r.Body, "status") != "ongoing" {
			t.Fatalf("want a trimmed title and status ongoing: %s", r.Raw)
		}
	})

	t.Run("rejects a missing or blank title", func(t *testing.T) {
		for _, title := range []any{nil, "", "   "} {
			expect(t, add(meeting(map[string]any{"title": title})), http.StatusBadRequest)
		}
	})

	t.Run("rejects an unknown type or status", func(t *testing.T) {
		expect(t, add(meeting(map[string]any{"event_type": "party"})), http.StatusBadRequest)
		expect(t, add(meeting(map[string]any{"event_type": nil})), http.StatusBadRequest)
		expect(t, add(meeting(map[string]any{"status": "paused"})), http.StatusBadRequest)
	})

	t.Run("rejects a meeting that ends before it starts", func(t *testing.T) {
		expect(t, add(meeting(map[string]any{"end_time": at(-time.Hour)})), http.StatusBadRequest)
	})

	t.Run("rejects a negative duration and a color that isn't #RRGGBB", func(t *testing.T) {
		expect(t, add(meeting(map[string]any{"duration_seconds": -60})), http.StatusBadRequest)
		expect(t, add(meeting(map[string]any{"color": "#1234567"})), http.StatusBadRequest)
		expect(t, add(meeting(map[string]any{"color": "green"})), http.StatusBadRequest)
	})

	t.Run("saves nothing it rejects", func(t *testing.T) {
		if n := count(); n != 3 {
			t.Fatalf("%d events in the workspace, want the 3 valid ones", n)
		}
	})

	var id string // the meeting the update steps work on

	t.Run("updates follow the same rules", func(t *testing.T) {
		r := add(meeting(nil))
		expect(t, r, http.StatusCreated)
		id = str(r.Body, "id")
		for _, body := range []map[string]any{
			{"title": ""},
			{"title": "   "},
			{"event_type": "party"},
			{"status": ""},
			{"status": "paused"},
			{"end_time": at(-time.Hour)},      // before the saved start
			{"start_time": at(2 * time.Hour)}, // after the saved end
			{"duration_seconds": -1},
			{"color": "#1234567"},
		} {
			if r := update(id, body); r.Code != http.StatusBadRequest {
				t.Fatalf("update %v: status = %d, want 400; body: %s", body, r.Code, r.Raw)
			}
		}
		var e models.Event
		if err := database.DB.First(&e, "id = ?", id).Error; err != nil {
			t.Fatal(err)
		}
		if e.Title != "Design review" || e.EventType != models.EventTypeMeeting || e.Status != models.EventStatusOngoing ||
			e.StartTime == nil || !e.StartTime.Equal(start) || e.EndTime == nil || !e.EndTime.Equal(start.Add(time.Hour)) ||
			e.DurationSeconds == nil || *e.DurationSeconds != 3600 || e.Color == nil || *e.Color != "#228B22" {
			t.Fatalf("a rejected update changed the meeting: %+v", e)
		}
	})

	t.Run("a null start can't hide an end before the start", func(t *testing.T) {
		update(id, map[string]any{"start_time": nil, "end_time": at(-time.Hour)})
		var e models.Event
		if err := database.DB.First(&e, "id = ?", id).Error; err != nil {
			t.Fatal(err)
		}
		if e.StartTime != nil && e.EndTime != nil && e.EndTime.Before(*e.StartTime) {
			t.Fatalf("saved a meeting that ends before it starts: start %v, end %v", e.StartTime, e.EndTime)
		}
	})

	t.Run("updates the app sends still work", func(t *testing.T) {
		r := update(id, map[string]any{"id": id, "title": "Renamed"})
		expect(t, r, http.StatusOK)
		if str(r.Body, "title") != "Renamed" || str(r.Body, "event_type") != "meeting" {
			t.Fatalf("rename changed more than the title: %s", r.Raw)
		}
		expect(t, update(id, map[string]any{"id": id, "status": "completed"}), http.StatusOK)
		r = update(id, meeting(map[string]any{"start_time": at(3 * time.Hour), "end_time": at(4 * time.Hour), "description": "moved"}))
		expect(t, r, http.StatusOK)
		if str(r.Body, "status") != "completed" || str(r.Body, "description") != "moved" || str(r.Body, "title") != "Design review" {
			t.Fatalf("unexpected meeting after moving it: %s", r.Raw)
		}
		if str(r.Body, "workspace_id") != u.DefaultWS || str(r.Body, "id") != id {
			t.Fatalf("update moved the event: %s", r.Raw)
		}
	})

	t.Run("update cannot move an event to another workspace or id", func(t *testing.T) {
		other := uuid.NewString()
		expect(t, update(id, map[string]any{"id": other, "workspace_id": other, "title": "Still here",
			"workspace": map[string]any{"id": u.DefaultWS, "name": "Renamed by an event", "owner_id": other}}), http.StatusOK)
		var e models.Event
		if err := database.DB.First(&e, "id = ?", id).Error; err != nil || e.WorkspaceID != u.DefaultWS || e.Title != "Still here" {
			t.Fatalf("event moved or lost: %+v (err %v)", e, err)
		}
		var ws models.Workspace
		if err := database.DB.First(&ws, "id = ?", u.DefaultWS).Error; err != nil || ws.Name != "Default Workspace" || ws.OwnerID != u.ID {
			t.Fatalf("an event update changed its workspace: %+v (err %v)", ws, err)
		}
	})

	t.Run("updating a missing event is a 404", func(t *testing.T) {
		expect(t, update(uuid.NewString(), map[string]any{"title": "Ghost"}), http.StatusNotFound)
	})
}
