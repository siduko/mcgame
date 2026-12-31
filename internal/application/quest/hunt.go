// Finds where a player can fight for an unfinished quest objective: the map and
// the normal monster that is either the kill target or drops the wanted item.

package quest

import (
	"math"

	"mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
)

const huntMaxLevelAbove = 5

type huntData interface {
	GetAllCreatures() []*models.CreatureTemplate
	GetCreatureLootByCreatureID(creatureID int) []*models.CreatureLootTemplate
	GetAllMaps() []*models.MapTemplate
	GetMapCreaturesByMapID(mapID int) []*models.MapCreatureTemplate
}

type HuntSpot struct {
	MapID    int
	MapName  string
	Creature string
	Level    int
}

func (s *Service) FindHuntSpot(progress *quest.QuestProgress, playerLevel, playerMapID int) (HuntSpot, bool) {
	if s.gameDataManager == nil || progress == nil {
		return HuntSpot{}, false
	}
	return findHuntSpot(s.gameDataManager, progress, playerLevel, playerMapID)
}

func findHuntSpot(data huntData, progress *quest.QuestProgress, playerLevel, playerMapID int) (HuntSpot, bool) {
	names := make(map[int]string)
	for _, creature := range data.GetAllCreatures() {
		names[int(creature.ID)] = creature.Name
	}
	targets := huntTargets(data, progress, names)
	if len(targets) == 0 {
		return HuntSpot{}, false
	}

	var best HuntSpot
	bestRank := math.MaxInt
	for _, m := range data.GetAllMaps() {
		if m.SafeFlag > 0 {
			continue
		}
		mapID := int(m.ID)
		for _, mc := range data.GetMapCreaturesByMapID(mapID) {
			cid, level := int(mc.Cid), int(mc.Level)
			if mc.BossFlag != 0 || !targets[cid] || level > playerLevel+huntMaxLevelAbove {
				continue
			}
			rank := level*100000 + mapID
			if mapID == playerMapID {
				rank = level
			}
			if rank < bestRank {
				bestRank = rank
				best = HuntSpot{MapID: mapID, MapName: m.Name, Creature: names[cid], Level: level}
			}
		}
	}
	return best, bestRank != math.MaxInt
}

func huntTargets(data huntData, progress *quest.QuestProgress, names map[int]string) map[int]bool {
	targets := make(map[int]bool)
	for _, objective := range progress.Objectives {
		if objective.IsComplete() {
			continue
		}
		switch objective.Type {
		case quest.ObjectiveKillMonster:
			targets[objective.Target] = true
		case quest.ObjectiveCollectItem:
			for cid := range names {
				for _, loot := range data.GetCreatureLootByCreatureID(cid) {
					forQuest := int(loot.Qid) == 0 || int(loot.Qid) == progress.QuestID
					sameItem := int(loot.ItemID) == objective.Target && int(loot.Type) == objective.ItemTableType
					if forQuest && sameItem && loot.Rate > 0 {
						targets[cid] = true
					}
				}
			}
		}
	}
	return targets
}
