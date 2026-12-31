// Finds the battle NPC that stands for a quest's unfinished kill objective, for
// monsters that never appear in random encounters.

package quest

import (
	"slices"

	"mcgame-server/internal/domain/creature"
	"mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
)

type bossData interface {
	GetAllMaps() []*models.MapTemplate
	GetNPCsByMapID(mapID int) []*models.NpcTemplate
}

func (s *Service) FindQuestBoss(progress *quest.QuestProgress, playerLevel int) (*models.NpcTemplate, bool) {
	if s.gameDataManager == nil || progress == nil {
		return nil, false
	}
	return findQuestBoss(s.gameDataManager, progress, playerLevel)
}

func findQuestBoss(data bossData, progress *quest.QuestProgress, playerLevel int) (*models.NpcTemplate, bool) {
	needsKill := slices.ContainsFunc(progress.Objectives, func(o quest.Objective) bool {
		return o.Type == quest.ObjectiveKillMonster && !o.IsComplete()
	})
	if !needsKill {
		return nil, false
	}
	for _, m := range data.GetAllMaps() {
		for _, npc := range data.GetNPCsByMapID(int(m.ID)) {
			switch creature.NPCType(npc.Type) {
			case creature.NPCTypeQuestBattle, creature.NPCTypeBattle, creature.NPCTypeStoryBattle:
			default:
				continue
			}
			if int(npc.Lv) > playerLevel+huntMaxLevelAbove {
				continue
			}
			if slices.Contains(npc.ParsePipeDelimitedInts(npc.SubType), progress.QuestID) {
				return npc, true
			}
		}
	}
	return nil, false
}
