package ports

import (
	"context"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/security"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/article"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/cheatsheet"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/contact"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/inquiry"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/link"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/profile"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/project"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/resume"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/role"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/skill"
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/user"
)

type Idempotency struct {
	Fingerprint string
	InquiryID   s.ID
}
type Work interface {
	NextID(context.Context) (s.ID, error)
	RefreshActor(context.Context) (security.Actor, error)
	RecordAudit(context.Context) error
	EnqueueRebuild(context.Context) error
	Users() user.Repository
	Roles() role.Repository
	LockIdentity(context.Context) error
	ActiveOwnerCount(context.Context) (int64, error)
	Contacts() contact.Repository
	Links() link.Repository
	Profiles() profile.Repository
	Projects() project.Repository
	Articles() article.Repository
	Resumes() resume.Repository
	Skills() skill.Repository
	CheatSheets() cheatsheet.Repository
	Inquiries() inquiry.Repository
	FindIdempotency(context.Context, string) (*Idempotency, error)
	RecordIdempotency(context.Context, string, Idempotency) error
	EnqueueNotification(context.Context, s.ID) error
	EnqueueInvalidation(context.Context) error
}
type UnitOfWork interface {
	Within(context.Context, func(Work) error) error
}
