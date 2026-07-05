package jobs

import (
	"fmt"
	"time"
)

func scheduledJobWindowStart(runAt time.Time) time.Time {
	if runAt.IsZero() {
		runAt = time.Now().UTC()
	}
	return runAt.UTC().Truncate(time.Hour)
}

func scheduledJobIdempotencyKey(jobName string, windowStart time.Time, policyOrRouteID string) string {
	return fmt.Sprintf("%s/%s/%s", jobName, windowStart.UTC().Format(time.RFC3339), policyOrRouteID)
}
