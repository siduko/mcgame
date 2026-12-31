package quest

import (
	"testing"

	"mcgame-server/internal/domain/quest"
)

func TestPetNeeds(t *testing.T) {
	needs := PetNeeds([]*quest.QuestProgress{{
		QuestID: 7,
		Objectives: []quest.Objective{
			{Type: quest.ObjectiveSubmitPet, Target: 81, Required: 5, Current: 2},
			{Type: quest.ObjectiveSubmitPet, Target: 82, Required: 1, Current: 1},
			{Type: quest.ObjectiveKillMonster, Target: 83, Required: 3},
		},
	}})

	want := PetNeed{CreatureID: 81, Count: 3, QuestID: 7}
	if len(needs) != 1 || needs[0] != want {
		t.Fatalf("PetNeeds() = %+v, want [%+v]", needs, want)
	}
}
