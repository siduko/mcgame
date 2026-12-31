// Class skill books ("Yếu Quyết Hệ ...") carry no skill id: their description
// lists the skill names the book can teach, after a colon.

package pet

import (
	"math/rand/v2"
	"strings"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
)

func listedSkillNames(description string) []string {
	_, list, found := strings.Cut(description, ":")
	if !found {
		return nil
	}
	list = strings.ReplaceAll(strings.Join(strings.Fields(list), " "), " và ", ",")

	var names []string
	for name := range strings.SplitSeq(list, ",") {
		if name = strings.TrimSpace(name); name != "" {
			names = append(names, name)
		}
	}
	return names
}

func (s *Service) pickListedPetSkill(p *domainpet.Pet, book *models.ItemTemplateTemplate) *models.SkillTemplate {
	lowest := make(map[string]*models.SkillTemplate)
	for _, name := range listedSkillNames(book.Description) {
		lowest[strings.ToLower(name)] = nil
	}
	if len(lowest) == 0 {
		return nil
	}

	for _, skill := range s.gameDataManager.GetAllSkills() {
		if skill == nil {
			continue
		}
		key := strings.ToLower(skill.Name)
		current, listed := lowest[key]
		if listed && (current == nil || int(skill.Level) < int(current.Level)) {
			lowest[key] = skill
		}
	}

	var learnable, fresh []*models.SkillTemplate
	for _, skill := range lowest {
		if skill == nil || !s.petCanLearnSkillTemplate(p, skill) {
			continue
		}
		learnable = append(learnable, skill)
		if !s.petHasConflictingSkill(p, skill) {
			fresh = append(fresh, skill)
		}
	}

	if len(fresh) > 0 {
		return fresh[rand.IntN(len(fresh))]
	}
	if len(learnable) > 0 {
		return learnable[0]
	}
	return nil
}
