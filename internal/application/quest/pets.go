// Lists the pets a player can catch in random encounters, with one map for each,
// and the pets that active quests still ask the player to hand in.

package quest

import (
	"cmp"
	"math"
	"slices"

	"mcgame-server/internal/domain/quest"
)

type PetSpot struct {
	CreatureID int
	Name       string
	Level      int
	MapID      int
	MapName    string
}

type PetNeed struct {
	CreatureID int
	Count      int
	QuestID    int
}

func (s *Service) CatchablePets(playerLevel, playerMapID int) []PetSpot {
	if s.gameDataManager == nil {
		return nil
	}
	return catchablePets(s.gameDataManager, playerLevel, playerMapID)
}

func (s *Service) CreatureName(creatureID int) string {
	return s.creatureTemplateName(creatureID)
}

func catchablePets(data huntData, playerLevel, playerMapID int) []PetSpot {
	names := make(map[int]string)
	for _, creature := range data.GetAllCreatures() {
		if int(creature.Catchable) == 1 {
			names[int(creature.ID)] = creature.Name
		}
	}

	best := make(map[int]PetSpot)
	ranks := make(map[int]int)
	for _, m := range data.GetAllMaps() {
		if m.SafeFlag > 0 {
			continue
		}
		mapID := int(m.ID)
		for _, mc := range data.GetMapCreaturesByMapID(mapID) {
			cid, level := int(mc.Cid), int(mc.Level)
			name, catchable := names[cid]
			if !catchable || mc.BossFlag != 0 {
				continue
			}
			rank := level*100000 + mapID
			if level > playerLevel+huntMaxLevelAbove {
				rank += math.MaxInt32
			} else if mapID == playerMapID {
				rank = level
			}
			if old, seen := ranks[cid]; !seen || rank < old {
				ranks[cid] = rank
				best[cid] = PetSpot{CreatureID: cid, Name: name, Level: level, MapID: mapID, MapName: m.Name}
			}
		}
	}

	spots := make([]PetSpot, 0, len(best))
	for _, spot := range best {
		spots = append(spots, spot)
	}
	slices.SortFunc(spots, func(a, b PetSpot) int {
		return cmp.Or(cmp.Compare(a.Level, b.Level), cmp.Compare(a.CreatureID, b.CreatureID))
	})
	return spots
}

func PetNeeds(active []*quest.QuestProgress) []PetNeed {
	var needs []PetNeed
	for _, progress := range active {
		for _, objective := range progress.Objectives {
			if objective.Type == quest.ObjectiveSubmitPet && !objective.IsComplete() {
				needs = append(needs, PetNeed{
					CreatureID: objective.Target,
					Count:      objective.Required - objective.Current,
					QuestID:    progress.QuestID,
				})
			}
		}
	}
	return needs
}
