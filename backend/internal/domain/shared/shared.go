package shared

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// ID is a PostgreSQL INTEGER identity. JSON uses decimal strings to preserve
// the existing HTTP contract; database parameters and scans use int32.
type ID int32

const (
	OwnerRoleID         ID = 1
	EditorRoleID        ID = 2
	ViewerRoleID        ID = 3
	WebsitePublishingID ID = 4
)

func (id ID) Valid() bool { return id > 0 }
func (id ID) String() string {
	if !id.Valid() {
		return ""
	}
	return strconv.FormatInt(int64(id), 10)
}

func ParseID(value string) ID {
	n, err := strconv.ParseInt(value, 10, 32)
	if err != nil || n <= 0 || strconv.FormatInt(n, 10) != value {
		return 0
	}
	return ID(n)
}

func (id ID) MarshalJSON() ([]byte, error) { return json.Marshal(id.String()) }
func (id *ID) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		// Accept numeric JSON IDs as well as the existing decimal-string contract.
		value = string(data)
	}
	if value == "" || value == "0" || value == "null" {
		*id = 0
		return nil
	}
	parsed := ParseID(value)
	if !parsed.Valid() {
		return Invalid("invalid integer ID")
	}
	*id = parsed
	return nil
}

// NewToken is for opaque correlation, JWT and cache/lease tokens, not record IDs.
func NewToken() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b[:])
}

type Root struct {
	ID                   ID
	Version              int64
	CreatedAt, UpdatedAt time.Time
}

func NewRoot(id ID) Root { now := time.Now().UTC(); return Root{id, 1, now, now} }
func (r Root) Validate() error {
	if !r.ID.Valid() || r.Version < 1 {
		return Invalid("invalid aggregate identity or version")
	}
	return nil
}

var ErrUnauthorized = errors.New("unauthorized")
var ErrForbidden = errors.New("forbidden")
var ErrInvalid = errors.New("invalid input")
var ErrNotFound = errors.New("not found")
var ErrConflict = errors.New("conflict")
var ErrUnavailable = errors.New("dependency unavailable")

func Invalid(message string) error { return fmt.Errorf("%w: %s", ErrInvalid, message) }
func Required(s string, max int) bool {
	return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= max
}
func UniqueIDs(ids []ID) bool {
	seen := map[ID]bool{}
	for _, id := range ids {
		if !id.Valid() || seen[id] {
			return false
		}
		seen[id] = true
	}
	return true
}
func Subset(ids, all []ID) bool {
	if !UniqueIDs(ids) {
		return false
	}
	set := map[ID]bool{}
	for _, id := range all {
		set[id] = true
	}
	for _, id := range ids {
		if !set[id] {
			return false
		}
	}
	return true
}

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func ValidSlug(s string) bool {
	return len(s) <= 160 && slugPattern.MatchString(s) && s != "featured" && s != "order"
}
func URL(s string, optional, asset bool) bool {
	if s == "" {
		return optional
	}
	if len(s) > 2048 || strings.ContainsAny(s, "\r\n\\\t") {
		return false
	}
	u, e := url.Parse(s)
	if e != nil {
		return false
	}
	if asset && strings.HasPrefix(s, "/assets/") && u.Host == "" && u.Scheme == "" && !strings.Contains(u.Path, "..") {
		return true
	}
	return (u.Scheme == "https" || u.Scheme == "http") && u.Hostname() != "" && u.User == nil
}

type ImageReference struct {
	URL, AltText  string
	Width, Height *int
}

func (i ImageReference) Valid(optional bool) bool {
	return URL(i.URL, optional, true) && (i.Width == nil || *i.Width > 0) && (i.Height == nil || *i.Height > 0)
}

type Status string

const (
	Draft     Status = "Draft"
	Published Status = "Published"
	Archived  Status = "Archived"
)

func (s Status) Valid() bool { return s == Draft || s == Published || s == Archived }

type ContentType string

const (
	Normal   ContentType = "Normal"
	Featured ContentType = "Featured"
)

func (t ContentType) Valid() bool { return t == Normal || t == Featured }

type Ordering struct {
	DisplayOrder  int
	FeaturedOrder *int
}

func (o Ordering) Valid() bool {
	return o.DisplayOrder >= 0 && (o.FeaturedOrder == nil || *o.FeaturedOrder >= 0)
}
func (o *Ordering) SetDisplayOrder(n int) error {
	if n < 0 {
		return Invalid("negative display order")
	}
	o.DisplayOrder = n
	return nil
}
func (o *Ordering) SetFeaturedOrder(n *int) error {
	if n != nil && *n < 0 {
		return Invalid("negative featured order")
	}
	if n == nil {
		o.FeaturedOrder = nil
	} else {
		v := *n
		o.FeaturedOrder = &v
	}
	return nil
}

// Date preserves source precision: YYYY, YYYY-MM or YYYY-MM-DD.
type Date string

func (d Date) Valid() bool {
	for _, layout := range []string{"2006", "2006-01", "2006-01-02"} {
		if t, e := time.Parse(layout, string(d)); e == nil && t.Year() > 0 {
			return true
		}
	}
	return false
}
func Dates(start Date, end *Date) bool {
	if !start.Valid() {
		return false
	}
	if end == nil {
		return true
	}
	if !end.Valid() {
		return false
	}
	a, b := string(start), string(*end)
	n := min(len(a), len(b))
	return a[:n] <= b[:n]
}
