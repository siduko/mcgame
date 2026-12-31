// RPC for the client add-on: where to fight for an active quest.

package quest

import (
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
)

func (h *Handler) AutoHuntSpot(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 || h.charService == nil {
		return nil, pkgerrors.ErrInvalidArgs
	}
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	questID, err := parseIntArg(args[0])
	if err != nil {
		return nil, pkgerrors.ErrInvalidArgs
	}
	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}
	active, err := h.questService.GetActiveQuests(ctx.Context, characterID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}
	for _, progress := range active {
		if progress.QuestID != questID {
			continue
		}
		spot, found := h.questService.FindHuntSpot(progress, char.Level, char.MapID)
		if !found {
			if npc, ok := h.questService.FindQuestBoss(progress, char.Level); ok {
				return map[string]interface{}{"flag": true, "npcId": int(npc.ID), "monster": npc.Name}, nil
			}
			break
		}
		return map[string]interface{}{
			"flag":    true,
			"mapId":   spot.MapID,
			"mapName": spot.MapName,
			"monster": spot.Creature,
			"level":   spot.Level,
		}, nil
	}
	return map[string]interface{}{"flag": false}, nil
}
