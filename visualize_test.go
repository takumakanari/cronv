package cronv

import (
	"context"
	"testing"
	"time"
)

func TestRecordIterNoOccurrence(t *testing.T) {
	start := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	record, _, err := newRecord(context.Background(), "0 0 31 2 * echo never", start, 60)
	if err != nil {
		t.Fatal(err)
	}
	if exec, ok := <-record.iter(); ok {
		t.Fatalf("unexpected execution for February 31: %+v", exec)
	}
}

func TestRecordIterIncludesEndTime(t *testing.T) {
	start := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	record, _, err := newRecord(context.Background(), "* * * * * echo every-minute", start, 1)
	if err != nil {
		t.Fatal(err)
	}
	execs := record.iter()
	if exec, ok := <-execs; !ok || !exec.Start.Equal(start.Add(time.Minute)) {
		t.Fatalf("expected execution at end time, got %+v", exec)
	}
	if exec, ok := <-execs; ok {
		t.Fatalf("unexpected execution after end time: %+v", exec)
	}
}
