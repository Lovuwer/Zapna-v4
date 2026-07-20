package picking

import (
	"encoding/base64"
	"sort"
	"time"
)

func QueueProjection(now time.Time, tasks []Task) []QueueItem {
	items := make([]QueueItem, 0, len(tasks))
	for _, task := range tasks {
		if task.Status != TaskStatusAvailable || now.Before(task.PickingReleaseAt) {
			continue
		}
		items = append(items, QueueItem{
			TenantID:         task.TenantID,
			OutletID:         task.OutletID,
			OrderID:          task.OrderID,
			TaskID:           task.TaskID,
			FulfilmentMode:   task.FulfilmentMode,
			PickingReleaseAt: task.PickingReleaseAt,
			Version:          task.Version,
			Cursor:           queueCursor(task),
		})
	}
	sort.Slice(items, func(left, right int) bool {
		if !items[left].PickingReleaseAt.Equal(items[right].PickingReleaseAt) {
			return items[left].PickingReleaseAt.Before(items[right].PickingReleaseAt)
		}
		if items[left].OrderID != items[right].OrderID {
			return items[left].OrderID < items[right].OrderID
		}
		return items[left].TaskID < items[right].TaskID
	})
	return items
}

func queueCursor(task Task) string {
	value := task.PickingReleaseAt.UTC().Format(time.RFC3339Nano) + "\x00" + task.OrderID
	return base64.RawURLEncoding.EncodeToString([]byte(value))
}
