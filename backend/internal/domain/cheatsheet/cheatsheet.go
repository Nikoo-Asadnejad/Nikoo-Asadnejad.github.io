package cheatsheet

import (
	"context"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"regexp"
	"strings"
)

var sha = regexp.MustCompile(`^[a-f0-9]{40}$`)

type CheatSheet struct {
	s.Root
	Slug, Title, ShortTitle, Description, RepositoryURL, SourceCommit, BodyMarkdown, Accent string
	SkillIDs                                                                                []s.ID
	DisplayOrder                                                                            int
	Status                                                                                  s.Status
}

func (c CheatSheet) Validate() error {
	if e := c.Root.Validate(); e != nil {
		return e
	}
	if !s.ValidSlug(c.Slug) || !s.Required(c.Title, 300) || !s.Required(c.ShortTitle, 100) || !s.Required(c.Description, 10000) || !s.URL(c.RepositoryURL, true, false) || c.SourceCommit != "" && (!sha.MatchString(c.SourceCommit) || c.RepositoryURL == "") || !s.UniqueIDs(c.SkillIDs) || c.DisplayOrder < 0 || !c.Status.Valid() || len(c.BodyMarkdown) > 2<<20 {
		return s.Invalid("invalid cheat sheet")
	}
	switch c.Accent {
	case "", "cyan", "magenta", "blue", "green":
	default:
		return s.Invalid("invalid accent")
	}
	if c.Status == s.Published && strings.TrimSpace(c.BodyMarkdown) == "" {
		return s.Invalid("empty markdown")
	}
	return nil
}
func (c *CheatSheet) ReplaceBody(body, commit string) error {
	q := *c
	q.BodyMarkdown = body
	q.SourceCommit = commit
	if err := q.Validate(); err != nil {
		return err
	}
	*c = q
	return nil
}
func (c *CheatSheet) SetDisplayOrder(n int) error {
	if n < 0 {
		return s.Invalid("negative order")
	}
	c.DisplayOrder = n
	return nil
}
func (c *CheatSheet) Publish() error {
	q := *c
	q.Status = s.Published
	if err := q.Validate(); err != nil {
		return err
	}
	*c = q
	return nil
}
func (c *CheatSheet) Archive() { c.Status = s.Archived }

type Repository interface {
	GetByID(context.Context, s.ID) (*CheatSheet, error)
	Add(context.Context, *CheatSheet) error
	Save(context.Context, *CheatSheet, int64) error
	Delete(context.Context, s.ID, int64) error
}
