// Sweep state machine: one running task, a FIFO queue and finished tasks
// waiting for their reward. Pure logic; money and EXP are handled by the caller.
package tasksweep

import (
	"errors"
	"slices"
)

var (
	ErrUnknownTask = errors.New("tasksweep: unknown task")
	ErrBusy        = errors.New("tasksweep: task already running, queued or unclaimed")
	ErrDailyLimit  = errors.New("tasksweep: daily limit reached")
	ErrNotRunning  = errors.New("tasksweep: task is not running")
	ErrNotFinished = errors.New("tasksweep: task is not finished")
)

type State struct {
	Day      string `json:"day"`
	Used     int    `json:"used"`
	Active   int    `json:"active"`
	Started  int64  `json:"started"`
	Queue    []int  `json:"queue"`
	Finished []int  `json:"finished"`
}

func (s *State) Rollover(day string) {
	if s.Day != day {
		s.Day, s.Used = day, 0
	}
}

func (s *State) Start(id int, nowMs int64) error {
	if _, ok := Lookup(id); !ok {
		return ErrUnknownTask
	}
	if s.Active == id || slices.Contains(s.Queue, id) || slices.Contains(s.Finished, id) {
		return ErrBusy
	}
	if s.Used >= DailyLimit {
		return ErrDailyLimit
	}
	s.Used++
	if s.Active == 0 {
		s.Active, s.Started = id, nowMs
		return nil
	}
	s.Queue = append(s.Queue, id)
	return nil
}

func (s *State) Cancel(id int, nowMs int64) (refund bool, err error) {
	if i := slices.Index(s.Queue, id); i >= 0 {
		s.Queue = slices.Delete(s.Queue, i, i+1)
		s.Used = max(s.Used-1, 0)
		return true, nil
	}
	if id == 0 || s.Active != id {
		return false, ErrNotRunning
	}
	s.next(nowMs)
	return false, nil
}

func (s *State) Complete(id int, nowMs int64, force bool) error {
	task, ok := Lookup(id)
	if !ok || s.Active != id {
		return ErrNotRunning
	}
	if !force && nowMs+completeSlack < s.Started+task.DurationMs() {
		return ErrNotFinished
	}
	s.Finished = append(s.Finished, id)
	s.next(nowMs)
	return nil
}

func (s *State) Claim(id int) error {
	i := slices.Index(s.Finished, id)
	if i < 0 {
		return ErrNotFinished
	}
	s.Finished = slices.Delete(s.Finished, i, i+1)
	return nil
}

func (s *State) next(nowMs int64) {
	s.Active, s.Started = 0, 0
	if len(s.Queue) > 0 {
		s.Active, s.Started = s.Queue[0], nowMs
		s.Queue = s.Queue[1:]
	}
}
