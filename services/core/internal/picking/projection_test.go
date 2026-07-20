package picking

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"
)

func TestQueueProjection(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 7, 20, 9, 0, 0, 0, time.UTC)
	task := fixturePickingState()
	task.Status = TaskStatusAvailable
	task.AssignedPickerID = ""
	task.PickingReleaseAt = now

	later := task
	later.TaskID = "task-later"
	later.OrderID = "order-later"
	later.PickingReleaseAt = now.Add(time.Minute)

	earlierOrder := task
	earlierOrder.TaskID = "task-earlier-order"
	earlierOrder.OrderID = "00000000-order"

	unreleased := task
	unreleased.TaskID = "task-unreleased"
	unreleased.OrderID = "order-unreleased"
	unreleased.PickingReleaseAt = now.Add(time.Nanosecond)

	claimed := task
	claimed.TaskID = "task-claimed"
	claimed.Status = TaskStatusPicking

	got := QueueProjection(now, []Task{later, task, unreleased, claimed, earlierOrder})
	if len(got) != 2 {
		t.Fatalf("queue length = %d, want 2: %#v", len(got), got)
	}
	if got[0].OrderID != earlierOrder.OrderID || got[1].OrderID != task.OrderID {
		t.Fatalf("queue order = %#v", got)
	}
	for _, item := range got {
		if item.Cursor == "" {
			t.Fatal("empty cursor")
		}
		if strings.Contains(item.Cursor, item.OrderID) {
			t.Fatalf("cursor leaks raw order ID: %q", item.Cursor)
		}
		if _, err := base64.RawURLEncoding.DecodeString(item.Cursor); err != nil {
			t.Fatalf("cursor is not opaque base64url: %v", err)
		}
	}

	again := QueueProjection(now, []Task{task, earlierOrder})
	if got[0].Cursor != again[0].Cursor || got[1].Cursor != again[1].Cursor {
		t.Fatalf("cursor changed across equivalent projections: %#v vs %#v", got, again)
	}
}
