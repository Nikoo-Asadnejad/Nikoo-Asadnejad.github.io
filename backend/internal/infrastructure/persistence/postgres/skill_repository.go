package postgres

import (
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/skill"
)

type SkillRow struct {
	Base
	Name           string
	IconKey        string
	Level          *skill.Level
	NormalizedName string
}

func (SkillRow) TableName() string { return "skills" }

func toSkill(x *skill.Skill) SkillRow {
	return SkillRow{Base: base(x.Root), Name: x.Name, IconKey: x.IconKey, Level: x.Level, NormalizedName: skill.Normalize(x.Name)}
}

func fromSkill(m SkillRow) *skill.Skill {
	return &skill.Skill{Root: root(m.Base), Name: m.Name, IconKey: m.IconKey, Level: m.Level}
}

func (w Work) Skills() skill.Repository {
	return repository[skill.Skill, SkillRow]{w.DB, toSkill, fromSkill, func(x *skill.Skill) error { return x.Validate() }, nil, nil, func(x *skill.Skill) s.ID { return x.ID }}
}
