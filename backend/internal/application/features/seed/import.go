package seed

import (
	"context"
	"errors"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/command"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/ports"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/article"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/cheatsheet"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/contact"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/link"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/profile"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/project"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/skill"
)

type Content struct {
	Links       []link.Link
	Contacts    []contact.Contact
	Profile     profile.Profile
	Projects    []project.Project
	Articles    []article.Article
	Skills      []skill.Skill
	Resume      resume.Resume
	CheatSheets []cheatsheet.CheatSheet
}
type ImportHandler struct {
	UOW         ports.UnitOfWork
	AfterCommit func(context.Context)
}

func insert[T any](ctx context.Context, r seedRepository[T], id s.ID, value *T) (bool, error) {
	_, e := r.GetByID(ctx, id)
	if e == nil {
		return false, nil
	}
	if !errors.Is(e, s.ErrNotFound) {
		return false, e
	}
	return true, r.Add(ctx, value)
}

type seedRepository[T any] interface {
	GetByID(context.Context, s.ID) (*T, error)
	Add(context.Context, *T) error
}

func (c ImportHandler) Handle(ctx context.Context, data Content) error {
	changed := false
	err := c.UOW.Within(ctx, func(w ports.Work) error {
		add := func(b bool, e error) error { changed = changed || b; return e }
		for _, x := range data.Links {
			if e := add(insert(ctx, w.Links(), x.ID, &x)); e != nil {
				return e
			}
		}
		for _, x := range data.Contacts {
			if e := command.EnsureLinks(ctx, w, x.LinkIDs); e != nil {
				return e
			}
			if e := add(insert(ctx, w.Contacts(), x.ID, &x)); e != nil {
				return e
			}
		}
		for _, x := range data.Skills {
			if e := add(insert(ctx, w.Skills(), x.ID, &x)); e != nil {
				return e
			}
		}
		for _, x := range data.Projects {
			if e := command.EnsureSkills(ctx, w, x.SkillIDs); e != nil {
				return e
			}
			if e := add(insert(ctx, w.Projects(), x.ID, &x)); e != nil {
				return e
			}
		}
		for _, x := range data.Articles {
			if e := add(insert(ctx, w.Articles(), x.ID, &x)); e != nil {
				return e
			}
		}
		for _, x := range data.CheatSheets {
			if e := command.EnsureSkills(ctx, w, x.SkillIDs); e != nil {
				return e
			}
			if e := add(insert(ctx, w.CheatSheets(), x.ID, &x)); e != nil {
				return e
			}
		}
		if e := command.EnsureLinks(ctx, w, data.Profile.LinkIDs); e != nil {
			return e
		}
		if e := command.EnsureLinks(ctx, w, data.Resume.LinkIDs); e != nil {
			return e
		}
		if e := command.EnsureContacts(ctx, w, data.Resume.ContactIDs); e != nil {
			return e
		}
		if e := command.EnsureSkills(ctx, w, data.Profile.HighlightSkillIDs); e != nil {
			return e
		}
		if e := add(insert(ctx, w.Profiles(), data.Profile.ID, &data.Profile)); e != nil {
			return e
		}
		if e := command.EnsureSkills(ctx, w, data.Resume.SkillIDs()); e != nil {
			return e
		}
		if e := command.EnsureProjects(ctx, w, data.Resume.ProjectIDs); e != nil {
			return e
		}
		if e := add(insert(ctx, w.Resumes(), data.Resume.ID, &data.Resume)); e != nil {
			return e
		}
		if changed {
			return w.EnqueueInvalidation(ctx)
		}
		return nil
	})
	if err == nil && changed && c.AfterCommit != nil {
		c.AfterCommit(ctx)
	}
	return err
}
