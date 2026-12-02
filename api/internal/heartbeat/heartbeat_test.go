package heartbeat_test

import (
	"testing"
	"time"

	"hotelpms/api/internal/heartbeat"
)

func TestLastIsEmptyUntilTheJobBeats(t *testing.T) {
	if _, ok := heartbeat.Last("never"); ok {
		t.Fatal("a job that never ran has a last run")
	}
	heartbeat.Beat("ran")
	got, ok := heartbeat.Last("ran")
	if !ok || time.Since(got) > time.Minute {
		t.Fatalf("last run %v %v", got, ok)
	}
}
