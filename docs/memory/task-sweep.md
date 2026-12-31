# Dungeon sweep (AutoTaskPanel)

Added 2026-12-31. Status: unit-tested, **not yet verified in the Flash client**.

- Code: `internal/application/tasksweep/`, `internal/presentation/rtmp/handlers/activity/task_sweep.go`.
- Client sends: `getAutoTaskData` (has responder), `autoTaskStart|Cancel|Complete|GetAward(id)`, `autoTaskCompleteByGold(id, quoteOnly)`.
- Server pushes `onAutoTaskStart` after each change. The handler body is not in the decompiled source (`CallBack.as` failed to decompile); the name was read from the running client, so its behaviour still needs a live check.
- Payload: `{todayNum, useNum, ct, data:{data:{id,st}, queue:{id:true}, finish:{id:true}}}`, times in ms.
- State lives in the character feature state `task_sweep`.
- Server-side design choices: 8 runs a day; EXP = battles x level x 100 x the client's `EXP_SWEEP` rate; no "cleared once" requirement; no item rewards.
- The client hides the panel button below character level 20 (`DailyActPanel.as`).
- Not implemented: Tu Hanh (51/52) and star palace (101-112), which use `TaskSweepPanel` (`taskSweep*` RPCs), and `autoTaskSweepSure|Cancel` (run all).
