package quest

import (
	"testing"

	"mcgame-server/internal/domain/creature"
	"mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
)

type fakeBossData struct{ npcs []*models.NpcTemplate }

func (f fakeBossData) GetAllMaps() []*models.MapTemplate {
	return []*models.MapTemplate{{ID: 1}}
}

func (f fakeBossData) GetNPCsByMapID(int) []*models.NpcTemplate { return f.npcs }

func TestFindQuestBoss(t *testing.T) {
	boss := &models.NpcTemplate{ID: 473, Type: float64(creature.NPCTypeQuestBattle), SubType: "170", Lv: 10}
	data := fakeBossData{npcs: []*models.NpcTemplate{boss}}
	kill := []quest.Objective{{Type: quest.ObjectiveKillMonster, Target: 155, Required: 1}}
	done := []quest.Objective{{Type: quest.ObjectiveKillMonster, Target: 155, Required: 1, Current: 1}}

	cases := []struct {
		name  string
		quest int
		obj   []quest.Objective
		level int
		want  bool
	}{
		{"open kill objective", 170, kill, 17, true},
		{"other quest", 171, kill, 17, false},
		{"objective done", 170, done, 17, false},
		{"boss too strong", 170, kill, 1, false},
	}
	for _, c := range cases {
		npc, found := findQuestBoss(data, &quest.QuestProgress{QuestID: c.quest, Objectives: c.obj}, c.level)
		if found != c.want || (found && npc.ID != 473) {
			t.Errorf("%s: found = %v, want %v", c.name, found, c.want)
		}
	}
}
