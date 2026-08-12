package domain

import (
	"encoding/json"
	"testing"
)

func TestSessionBookLifecycle(t *testing.T) {
	engine := NewSessionBook()
	if err := engine.OpenTenant(); err != nil {
		t.Fatal(err)
	}
	if err := engine.RegisterSession(SessionBookRecord{ID: "primary", Quantity: 4, Labels: map[string]string{"zone": "a"}}); err != nil {
		t.Fatal(err)
	}
	if err := engine.TouchSession("primary", 3); err != nil {
		t.Fatal(err)
	}
	if err := engine.ExpireSession("primary", 2); err != nil {
		t.Fatal(err)
	}
	if got := engine.CountActive(); got != 5 {
		t.Fatalf("count = %d; want 5", got)
	}
	if err := engine.CloseTenant(); err != nil {
		t.Fatal(err)
	}
}

func TestSessionBookPrioritiesAndExport(t *testing.T) {
	engine := NewSessionBook()
	_ = engine.RegisterSession(SessionBookRecord{ID: "low", Quantity: 1})
	_ = engine.RegisterSession(SessionBookRecord{ID: "high", Quantity: 2})
	if err := engine.PrioritizeSession("high", 9); err != nil {
		t.Fatal(err)
	}
	values := engine.List()
	if len(values) != 2 || values[0].ID != "high" {
		t.Fatalf("unexpected order: %#v", values)
	}
	values[0].Labels = map[string]string{"changed": "yes"}
	data, err := engine.ExportSessions()
	if err != nil || !json.Valid(data) {
		t.Fatalf("invalid export: %s, %v", data, err)
	}
}

func TestSessionBookRejectsInvalidOperations(t *testing.T) {
	engine := NewSessionBook()
	if err := engine.RegisterSession(SessionBookRecord{}); err == nil {
		t.Fatal("expected blank id error")
	}
	if err := engine.RegisterSession(SessionBookRecord{ID: "one", Quantity: 1}); err != nil {
		t.Fatal(err)
	}
	if err := engine.RegisterSession(SessionBookRecord{ID: "one"}); err == nil {
		t.Fatal("expected duplicate error")
	}
	if err := engine.ExpireSession("one", 2); err == nil {
		t.Fatal("expected insufficient quantity error")
	}
	if err := engine.PrioritizeSession("missing", 1); err == nil {
		t.Fatal("expected missing record error")
	}
}
