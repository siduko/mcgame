// AutoTaskPanel (dungeon sweep) RPCs. The client sends start/cancel/complete/
// award without a responder, so every change is pushed back with onAutoTaskStart.
package activity

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"mcgame-server/internal/application/tasksweep"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const taskSweepFeatureKey = "task_sweep"

type sweepRequest struct {
	ctx    *rtmp.RPCContext
	charID int64
	char   *domainchar.Character
	state  *tasksweep.State
	now    int64
}

func (h *Handler) registerTaskSweepHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("getAutoTaskData", h.taskSweepHandler("getAutoTaskData", h.getAutoTaskData))
	dispatcher.Register("autoTaskStart", h.taskSweepHandler("autoTaskStart", h.autoTaskStart))
	dispatcher.Register("autoTaskCancel", h.taskSweepHandler("autoTaskCancel", h.autoTaskCancel))
	dispatcher.Register("autoTaskComplete", h.taskSweepHandler("autoTaskComplete", h.autoTaskComplete))
	dispatcher.Register("autoTaskCompleteByGold", h.taskSweepHandler("autoTaskCompleteByGold", h.autoTaskCompleteByGold))
	dispatcher.Register("autoTaskGetAward", h.taskSweepHandler("autoTaskGetAward", h.autoTaskGetAward))
}

func (h *Handler) taskSweepHandler(method string, run func(*sweepRequest, []interface{}) (interface{}, error)) rtmp.HandlerFunc {
	return func(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
		h.taskSweepMu.Lock()
		defer h.taskSweepMu.Unlock()

		charID, char, err := h.loadActivityCharacter(ctx, method)
		if err != nil {
			return nil, err
		}
		if char == nil || h.statFeatureRepo == nil {
			return nil, pkgerrors.ErrNotFound
		}
		state, err := h.loadTaskSweep(ctx.Context, charID)
		if err != nil {
			return nil, err
		}
		now := time.Now()
		state.Rollover(legacyActivityDayStamp(now))
		return run(&sweepRequest{ctx: ctx, charID: charID, char: char, state: state, now: now.UnixMilli()}, args)
	}
}

func (h *Handler) getAutoTaskData(req *sweepRequest, _ []interface{}) (interface{}, error) {
	return taskSweepPayload(req), nil
}

func (h *Handler) autoTaskStart(req *sweepRequest, args []interface{}) (interface{}, error) {
	task, err := sweepTaskArg(args)
	if err != nil {
		return nil, err
	}
	if req.char.Money < task.Silver {
		return h.rejectTaskSweep(req, "Không đủ bạc.")
	}
	if err := req.state.Start(task.ID, req.now); err != nil {
		return h.rejectTaskSweep(req, taskSweepMessage(err))
	}
	req.char.Money -= task.Silver
	if err := h.commitTaskSweep(req); err != nil {
		return nil, err
	}
	h.sendActivityCallback(req.ctx, "onAddMoney", float64(req.charID), "money", float64(-task.Silver), float64(req.char.Money))
	return h.pushTaskSweep(req)
}

func (h *Handler) autoTaskCancel(req *sweepRequest, args []interface{}) (interface{}, error) {
	task, err := sweepTaskArg(args)
	if err != nil {
		return nil, err
	}
	refund, err := req.state.Cancel(task.ID, req.now)
	if err != nil {
		return h.rejectTaskSweep(req, taskSweepMessage(err))
	}
	if refund {
		req.char.Money += task.Silver
	}
	if err := h.commitTaskSweep(req); err != nil {
		return nil, err
	}
	if refund {
		h.sendActivityCallback(req.ctx, "onAddMoney", float64(req.charID), "money", float64(task.Silver), float64(req.char.Money))
	}
	return h.pushTaskSweep(req)
}

func (h *Handler) autoTaskComplete(req *sweepRequest, args []interface{}) (interface{}, error) {
	task, err := sweepTaskArg(args)
	if err != nil {
		return nil, err
	}
	if err := req.state.Complete(task.ID, req.now, false); err != nil {
		return h.rejectTaskSweep(req, taskSweepMessage(err))
	}
	if err := h.commitTaskSweep(req); err != nil {
		return nil, err
	}
	return h.pushTaskSweep(req)
}

func (h *Handler) autoTaskCompleteByGold(req *sweepRequest, args []interface{}) (interface{}, error) {
	task, err := sweepTaskArg(args)
	if err != nil {
		return nil, err
	}
	if len(args) > 1 {
		if quoteOnly, _ := args[1].(bool); quoteOnly {
			return float64(task.Gold), nil
		}
	}
	balance, key := &req.char.GoldBind, "goldBind"
	if *balance < task.Gold {
		balance, key = &req.char.Gold, "gold"
	}
	if *balance < task.Gold {
		return h.rejectTaskSweep(req, "Không đủ vàng.")
	}
	if err := req.state.Complete(task.ID, req.now, true); err != nil {
		return h.rejectTaskSweep(req, taskSweepMessage(err))
	}
	*balance -= task.Gold
	total := *balance
	if err := h.commitTaskSweep(req); err != nil {
		return nil, err
	}
	h.sendActivityCallback(req.ctx, "onAddMoney", float64(req.charID), key, float64(-task.Gold), float64(total))
	return h.pushTaskSweep(req)
}

func (h *Handler) autoTaskGetAward(req *sweepRequest, args []interface{}) (interface{}, error) {
	task, err := sweepTaskArg(args)
	if err != nil {
		return nil, err
	}
	if err := req.state.Claim(task.ID); err != nil {
		return h.rejectTaskSweep(req, taskSweepMessage(err))
	}
	exp := task.Exp(req.char.Level)
	leveledUp := req.char.GainExperience(exp)
	if err := h.commitTaskSweep(req); err != nil {
		return nil, err
	}
	rtmputils.SendExpAndLevelUpCallbacks(req.ctx.Connection, req.char, exp, leveledUp)
	h.sendActivityCallback(req.ctx, "onBlueMsg", fmt.Sprintf("Tự động hoàn thành: nhận %d kinh nghiệm", exp))
	return h.pushTaskSweep(req)
}

func (h *Handler) loadTaskSweep(ctx context.Context, charID int64) (*tasksweep.State, error) {
	rows, err := h.statFeatureRepo.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return nil, err
	}
	state := &tasksweep.State{}
	for _, row := range rows {
		if row == nil || row.FeatureKey != taskSweepFeatureKey {
			continue
		}
		raw, err := json.Marshal(row.State)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(raw, state); err != nil {
			return nil, err
		}
	}
	return state, nil
}

func (h *Handler) commitTaskSweep(req *sweepRequest) error {
	raw, err := json.Marshal(req.state)
	if err != nil {
		return err
	}
	stored := map[string]interface{}{}
	if err := json.Unmarshal(raw, &stored); err != nil {
		return err
	}
	if err := h.characterRepo.Update(req.ctx.Context, req.char); err != nil {
		return err
	}
	return h.statFeatureRepo.UpsertCharacterFeatureState(req.ctx.Context, &domainfeature.CharacterFeatureState{
		CharacterID: req.charID,
		FeatureKey:  taskSweepFeatureKey,
		State:       stored,
	})
}

func (h *Handler) pushTaskSweep(req *sweepRequest) (interface{}, error) {
	payload := taskSweepPayload(req)
	h.sendActivityCallback(req.ctx, "onAutoTaskStart", payload)
	h.logger.Info("task sweep updated", zap.Int64("character_id", req.charID), zap.Any("state", req.state))
	return payload, nil
}

func (h *Handler) rejectTaskSweep(req *sweepRequest, message string) (interface{}, error) {
	h.sendActivityCallback(req.ctx, "onBlueMsg", message)
	return nil, nil
}

func taskSweepPayload(req *sweepRequest) map[string]interface{} {
	queue := map[string]interface{}{}
	for _, id := range req.state.Queue {
		queue[strconv.Itoa(id)] = true
	}
	finish := map[string]interface{}{}
	for _, id := range req.state.Finished {
		finish[strconv.Itoa(id)] = true
	}
	data := map[string]interface{}{"queue": queue, "finish": finish}
	if req.state.Active != 0 {
		data["data"] = map[string]interface{}{"id": req.state.Active, "st": float64(req.state.Started)}
	}
	return map[string]interface{}{
		"todayNum": tasksweep.DailyLimit,
		"useNum":   req.state.Used,
		"ct":       float64(req.now),
		"data":     data,
	}
}

func sweepTaskArg(args []interface{}) (tasksweep.Task, error) {
	if len(args) == 0 {
		return tasksweep.Task{}, pkgerrors.ErrInvalidArgs
	}
	id, ok := parseIntArg(args[0])
	if !ok {
		return tasksweep.Task{}, pkgerrors.ErrInvalidArgs
	}
	task, found := tasksweep.Lookup(id)
	if !found {
		return tasksweep.Task{}, pkgerrors.ErrInvalidArgs
	}
	return task, nil
}

func taskSweepMessage(err error) string {
	switch err {
	case tasksweep.ErrBusy:
		return "Phụ bản này đang chạy, đang đợi hoặc chưa nhận thưởng."
	case tasksweep.ErrDailyLimit:
		return "Đã hết lượt tự động hôm nay."
	case tasksweep.ErrNotFinished:
		return "Chưa hoàn thành."
	default:
		return "Không thể thực hiện."
	}
}
