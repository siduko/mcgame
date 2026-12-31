package quest

import (
	"testing"

	"mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
)

type fakeHuntData struct{}

func (fakeHuntData) GetAllCreatures() []*models.CreatureTemplate {
	return []*models.CreatureTemplate{{ID: 4, Name: "tree"}, {ID: 42, Name: "golem"}}
}

func (fakeHuntData) GetCreatureLootByCreatureID(cid int) []*models.CreatureLootTemplate {
	qid := 30.0
	if cid == 42 {
		qid = 324
	}
	return []*models.CreatureLootTemplate{{Cid: float64(cid), ItemID: 736, Type: 29, Qid: qid, Rate: 100}}
}

func (fakeHuntData) GetAllMaps() []*models.MapTemplate {
	return []*models.MapTemplate{{ID: 3, Name: "arena"}, {ID: 4, Name: "valley"}, {ID: 9, Name: "town", SafeFlag: 1}}
}

func (fakeHuntData) GetMapCreaturesByMapID(mapID int) []*models.MapCreatureTemplate {
	switch mapID {
	case 3:
		return []*models.MapCreatureTemplate{{Cid: 4, Level: 3}}
	case 4:
		return []*models.MapCreatureTemplate{{Cid: 42, Level: 11}}
	}
	return []*models.MapCreatureTemplate{{Cid: 4, Level: 1}}
}

func TestFindHuntSpot(t *testing.T) {
	collect := func(questID, current int) *quest.QuestProgress {
		return &quest.QuestProgress{QuestID: questID, Objectives: []quest.Objective{
			{Type: quest.ObjectiveCollectItem, Target: 736, ItemTableType: 29, Required: 3, Current: current},
		}}
	}
	tests := []struct {
		name     string
		progress *quest.QuestProgress
		level    int
		wantMap  int
	}{
		{"loot bound to the quest, safe map skipped", collect(30, 0), 16, 3},
		{"loot of another quest is ignored", collect(324, 0), 16, 4},
		{"monster far above the player", collect(324, 0), 2, 0},
		{"objective already done", collect(30, 3), 16, 0},
		{"kill objective", &quest.QuestProgress{Objectives: []quest.Objective{{Type: quest.ObjectiveKillMonster, Target: 42, Required: 1}}}, 16, 4},
		{"item nothing drops", &quest.QuestProgress{QuestID: 30, Objectives: []quest.Objective{{Type: quest.ObjectiveCollectItem, Target: 525, ItemTableType: 29, Required: 1}}}, 16, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			spot, found := findHuntSpot(fakeHuntData{}, test.progress, test.level, 1)
			if found != (test.wantMap != 0) || spot.MapID != test.wantMap {
				t.Fatalf("spot %+v found %v, want map %d", spot, found, test.wantMap)
			}
		})
	}
}
