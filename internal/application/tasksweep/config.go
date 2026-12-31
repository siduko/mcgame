// Dungeon entries of the AutoTaskPanel. Names, battle counts, silver, gold,
// duration and EXP multipliers mirror GamePredef.TASK / EXP_SWEEP in the Flash
// client, which displays them; change them only together with what the client shows.
// The base EXP per level is a server-side choice (the client does not define it).
package tasksweep

type Task struct {
	ID          int
	Battles     int
	Silver      int64
	Gold        int64
	PerBattleMs int64
	ExpRate     float64
}

const (
	DailyLimit    = 8
	expPerLevel   = 100
	battleTimeMs  = 180000
	completeSlack = 3000
)

var tasks = map[int]Task{
	1:  {1, 6, 200000, 9, battleTimeMs, 1.5},
	2:  {2, 6, 200000, 9, battleTimeMs, 2.8},
	3:  {3, 6, 200000, 9, battleTimeMs, 2.4},
	4:  {4, 7, 150000, 10, battleTimeMs, 1.8},
	5:  {5, 7, 200000, 10, battleTimeMs, 2.28},
	6:  {6, 8, 250000, 12, battleTimeMs, 2.5},
	7:  {7, 7, 150000, 10, battleTimeMs, 2.1},
	8:  {8, 7, 200000, 10, battleTimeMs, 2.6},
	9:  {9, 8, 250000, 12, battleTimeMs, 2.88},
	10: {10, 7, 150000, 10, battleTimeMs, 2.14},
	11: {11, 7, 200000, 10, battleTimeMs, 2.85},
	12: {12, 8, 200000, 12, battleTimeMs, 3.12},
	13: {13, 7, 100000, 10, battleTimeMs, 2.14},
	14: {14, 7, 150000, 10, battleTimeMs, 2.85},
	15: {15, 8, 200000, 12, battleTimeMs, 3.12},
	16: {16, 8, 200000, 12, battleTimeMs, 3.0},
}

func Lookup(id int) (Task, bool) {
	t, ok := tasks[id]
	return t, ok
}

func (t Task) DurationMs() int64 { return int64(t.Battles) * t.PerBattleMs }

func (t Task) Exp(level int) int64 {
	return int64(float64(t.Battles*level*expPerLevel) * t.ExpRate)
}
