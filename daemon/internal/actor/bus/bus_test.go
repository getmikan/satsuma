package bus

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/getmikan/satsuma/daemon/internal/apiv1"
)

func fixedNow() time.Time { return time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC) }

func TestBusFiltersByType(t *testing.T) {
	b := New(fixedNow, 4)
	logs, cancelLogs := b.Subscribe([]string{apiv1.EventLog})
	defer cancelLogs()
	all, cancelAll := b.Subscribe(nil)
	defer cancelAll()

	b.Publish(apiv1.EventStatusChanged, apiv1.Ok{OK: true})
	b.Publish(apiv1.EventLog, apiv1.LogLine{Message: "x"})

	if e := <-logs; e.Type != apiv1.EventLog {
		t.Fatalf("log subscriber got %s", e.Type)
	}
	if e := <-all; e.Type != apiv1.EventStatusChanged || string(e.Data) != `{"ok":true}` {
		t.Fatalf("first event %+v", e)
	}
	if e := <-all; e.Type != apiv1.EventLog {
		t.Fatalf("second event %+v", e)
	}
	select {
	case e := <-logs:
		t.Fatalf("unexpected %+v", e)
	default:
	}
}

func TestBusCountsAndReportsDrops(t *testing.T) {
	b := New(fixedNow, 2)
	events, cancel := b.Subscribe(nil)
	defer cancel()
	for range 5 {
		b.Publish(apiv1.EventLog, apiv1.LogLine{Message: "x"})
	}
	// Two fit; three are lost. Reading makes room for the report.
	<-events
	<-events
	b.Publish(apiv1.EventStatusChanged, apiv1.Ok{OK: true})
	dropped := <-events
	if dropped.Type != apiv1.EventDropped {
		t.Fatalf("expected a dropped event first, got %s", dropped.Type)
	}
	var payload apiv1.Dropped
	if err := json.Unmarshal(dropped.Data, &payload); err != nil || payload.Count != 3 {
		t.Fatalf("dropped payload %s (%v)", dropped.Data, err)
	}
	if next := <-events; next.Type != apiv1.EventStatusChanged {
		t.Fatalf("the newer event must follow the report, got %s", next.Type)
	}
}

func TestBusUnencodablePayloadCountsAsDropped(t *testing.T) {
	b := New(fixedNow, 4)
	events, cancel := b.Subscribe(nil)
	defer cancel()
	b.Publish(apiv1.EventLog, map[string]any{"bad": func() {}})
	b.Publish(apiv1.EventLog, apiv1.LogLine{Message: "after"})
	if e := <-events; e.Type != apiv1.EventDropped {
		t.Fatalf("got %s, want dropped", e.Type)
	}
}

func TestBusCancelClosesTheChannel(t *testing.T) {
	b := New(fixedNow, 1)
	events, cancel := b.Subscribe(nil)
	cancel()
	cancel()
	if _, ok := <-events; ok {
		t.Fatal("channel still open")
	}
	b.Publish(apiv1.EventLog, apiv1.LogLine{}) // must not panic on a closed channel
}
