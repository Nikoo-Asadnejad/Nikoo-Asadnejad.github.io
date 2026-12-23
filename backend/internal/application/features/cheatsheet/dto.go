package cheatsheet

import (
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/features/skill"
)

type CheatSheet struct {
	ID            string        `json:"id"`
	Slug          string        `json:"slug"`
	Title         string        `json:"title"`
	ShortTitle    string        `json:"shortTitle"`
	Description   string        `json:"description"`
	RepositoryURL string        `json:"repositoryUrl"`
	SourceCommit  string        `json:"sourceCommit"`
	Accent        string        `json:"accent"`
	DisplayOrder  int           `json:"displayOrder"`
	Skills        []skill.Skill `json:"skills"`
	SectionCount  int           `json:"sectionCount"`
	CommandCount  int           `json:"commandCount"`
	Sections      []Section     `json:"sections,omitempty"`
}
type Block struct {
	Type     string     `json:"type"`
	Text     string     `json:"text,omitempty"`
	Title    string     `json:"title,omitempty"`
	Level    int        `json:"level,omitempty"`
	Items    []string   `json:"items,omitempty"`
	Language string     `json:"language,omitempty"`
	Code     string     `json:"code,omitempty"`
	Headers  []string   `json:"headers,omitempty"`
	Rows     [][]string `json:"rows,omitempty"`
}
type Section struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Blocks []Block `json:"blocks"`
}
type MarkdownParser interface{ Parse(string) ([]Section, int) }
