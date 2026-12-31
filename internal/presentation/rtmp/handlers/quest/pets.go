// RPC for the client add-on: catchable pets and the pets active quests ask for.

package quest

import (
	appquest "mcgame-server/internal/application/quest"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
)

func (h *Handler) AutoPetList(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if h.charService == nil {
		return nil, pkgerrors.ErrInvalidArgs
	}
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	char, err := h.charService.GetByID(ctx.Context, characterID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}
	active, err := h.questService.GetActiveQuests(ctx.Context, characterID)
	if err != nil {
		return rtmp.ErrorToResponse(err), nil
	}

	pets := []interface{}{}
	spots := map[int]map[string]interface{}{}
	for _, spot := range h.questService.CatchablePets(char.Level, char.MapID) {
		entry := map[string]interface{}{
			"name":    spot.Name,
			"level":   spot.Level,
			"mapId":   spot.MapID,
			"mapName": spot.MapName,
		}
		spots[spot.CreatureID] = entry
		pets = append(pets, entry)
	}

	needs := []interface{}{}
	blocked := []interface{}{}
	for _, need := range appquest.PetNeeds(active) {
		spot, found := spots[need.CreatureID]
		if !found {
			blocked = append(blocked, map[string]interface{}{"name": h.questService.CreatureName(need.CreatureID), "count": need.Count})
			continue
		}
		entry := map[string]interface{}{"count": need.Count, "questId": need.QuestID}
		for key, value := range spot {
			entry[key] = value
		}
		needs = append(needs, entry)
	}
	return map[string]interface{}{"pets": pets, "needs": needs, "blocked": blocked}, nil
}
