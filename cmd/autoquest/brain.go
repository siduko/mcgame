//go:build windows

// Decision rules: open dialogs are handled first; world clicks wait until the
// screen stops moving so that auto walking and battles are not interrupted.
package main

type point struct{ x, y int }

type actionKind string

const (
	actionWait    actionKind = "wait"
	actionAccept  actionKind = "accept quest"
	actionDone    actionKind = "finish quest"
	actionPick    actionKind = "open dialog entry"
	actionLeave   actionKind = "close dialog"
	actionTracker actionKind = "follow tracker link"
	actionTalk    actionKind = "talk to NPC"
)

type action struct {
	kind actionKind
	at   point
}

type observation struct {
	accept, done, leave   *point
	turnIn, take, tracker *point
	dialogHasQuest        bool
}

var (
	entryOffset = point{-52, -186}
	npcOffset   = point{0, 104}
)

type brain struct{ followed bool }

func (b *brain) decide(o observation, still bool) action {
	switch {
	case o.done != nil:
		return action{actionDone, *o.done}
	case o.accept != nil:
		return action{actionAccept, *o.accept}
	case o.leave != nil && o.dialogHasQuest:
		return action{actionPick, o.leave.add(entryOffset)}
	case o.leave != nil:
		return action{actionLeave, *o.leave}
	case !still:
		return action{kind: actionWait}
	case o.turnIn != nil:
		b.followed = false
		return action{actionTalk, o.turnIn.add(npcOffset)}
	case o.tracker != nil && !b.followed:
		b.followed = true
		return action{actionTracker, *o.tracker}
	case o.take != nil:
		b.followed = false
		return action{actionTalk, o.take.add(npcOffset)}
	case o.tracker != nil:
		return action{actionTracker, *o.tracker}
	default:
		return action{kind: actionWait}
	}
}

func (p point) add(o point) point { return point{p.x + o.x, p.y + o.y} }
