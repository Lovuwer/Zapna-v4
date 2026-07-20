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

	ownClaimed := task
	ownClaimed.TaskID = "task-own-claimed"
	ownClaimed.OrderID = "order-claimed"
	ownClaimed.AssignedPickerID = "picker-a"
	ownClaimed.Status = TaskStatusClaimed

	ownPicking := task
	ownPicking.TaskID = "task-own-picking"
	ownPicking.OrderID = "order-picking"
	ownPicking.AssignedPickerID = "picker-a"
	ownPicking.Status = TaskStatusPicking

	unassignedActive := task
	unassignedActive.TaskID = "task-unassigned"
	unassignedActive.OrderID = "order-unassigned"
	unassignedActive.Status = TaskStatusPicking

	terminal := task
	terminal.TaskID = "task-terminal"
	terminal.OrderID = "order-terminal"
	terminal.AssignedPickerID = "picker-a"
	terminal.Status = TaskStatusPacked

	got := QueueProjection(now, []Task{
		later, task, unreleased, unassignedActive, terminal, earlierOrder, ownPicking, ownClaimed,
	})
	if len(got) != 4 {
		t.Fatalf("queue length = %d, want 4: %#v", len(got), got)
	}
	wantOrderIDs := []string{earlierOrder.OrderID, task.OrderID, ownClaimed.OrderID, ownPicking.OrderID}
	wantStatuses := []TaskStatus{
		TaskStatusAvailable, TaskStatusAvailable, TaskStatusClaimed, TaskStatusPicking,
	}
	for index := range got {
		if got[index].OrderID != wantOrderIDs[index] || got[index].Status != wantStatuses[index] {
			t.Fatalf("queue item %d = %#v, want order %q status %q", index, got[index], wantOrderIDs[index], wantStatuses[index])
		}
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

	again := QueueProjection(now, []Task{task, earlierOrder, ownClaimed, ownPicking})
	for index := range got {
		if got[index].Cursor != again[index].Cursor {
			t.Fatalf("cursor changed across equivalent projections: %#v vs %#v", got, again)
		}
	}
}
