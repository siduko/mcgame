package tasksweep

import (
	"errors"
	"testing"
)

func TestStartQueuesAndCompletePromotes(t *testing.T) {
	s := &State{}
	s.Rollover("2026-12-31")
	if err := s.Start(1, 1000); err != nil {
		t.Fatal(err)
	}
	if err := s.Start(2, 1000); err != nil {
		t.Fatal(err)
	}
	if err := s.Start(1, 1000); !errors.Is(err, ErrBusy) {
		t.Fatalf("want ErrBusy, got %v", err)
	}
	if err := s.Complete(1, 2000, false); !errors.Is(err, ErrNotFinished) {
		t.Fatalf("want ErrNotFinished, got %v", err)
	}
	task, _ := Lookup(1)
	done := 1000 + task.DurationMs()
	if err := s.Complete(1, done, false); err != nil {
		t.Fatal(err)
	}
	if s.Active != 2 || s.Started != done {
		t.Fatalf("queued task not promoted: %+v", s)
	}
	if err := s.Claim(1); err != nil {
		t.Fatal(err)
	}
	if err := s.Claim(1); !errors.Is(err, ErrNotFinished) {
		t.Fatalf("double claim allowed: %v", err)
	}
}

func TestDailyLimitAndRefund(t *testing.T) {
	s := &State{Day: "d"}
	for id := 1; id <= DailyLimit; id++ {
		if err := s.Start(id, 0); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Start(9, 0); !errors.Is(err, ErrDailyLimit) {
		t.Fatalf("want ErrDailyLimit, got %v", err)
	}
	refund, err := s.Cancel(2, 0)
	if err != nil || !refund || s.Used != DailyLimit-1 {
		t.Fatalf("queued cancel: refund=%v used=%d err=%v", refund, s.Used, err)
	}
	refund, err = s.Cancel(1, 0)
	if err != nil || refund {
		t.Fatalf("running cancel must not refund: %v %v", refund, err)
	}
	s.Rollover("next")
	if s.Used != 0 {
		t.Fatal("daily counter not reset")
	}
}
