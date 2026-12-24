package resume

import s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"

func (r *Resume) PatchContacts(add, remove []s.ID) error {
	ids, e := s.PatchReferences(r.ContactIDs, add, remove)
	if e == nil {
		r.ContactIDs = ids
	}
	return e
}
func (r *Resume) PatchSkills(groupID s.ID, add, remove []s.ID) error {
	for n, g := range r.SkillGroups {
		if g.ID == groupID {
			ids, e := s.PatchReferences(g.SkillIDs, add, remove)
			if e != nil {
				return e
			}
			groups := append([]SkillGroup{}, r.SkillGroups...)
			groups[n].SkillIDs = ids
			return r.SetSkillGroups(groups)
		}
	}
	return s.ErrNotFound
}
