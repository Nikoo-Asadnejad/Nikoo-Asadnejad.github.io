package postgres

import (
	"fmt"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
	"strings"
	"time"
)

func dateText(v string) string {
	for _, l := range []string{"2006-01-02", "2006-01", "2006"} {
		if t, e := time.Parse(l, v); e == nil {
			switch l {
			case "2006-01-02":
				return t.Format("Jan 2, 2006")
			case "2006-01":
				return t.Format("Jan 2006")
			default:
				return v
			}
		}
	}
	return v
}

func datePtr(d *s.Date) *string {
	if d == nil {
		return nil
	}
	v := string(*d)
	return &v
}

func period(a s.Date, b *s.Date) string {
	end := "Present"
	if b != nil {
		end = dateText(string(*b))
	}
	return dateText(string(a)) + " – " + end
}

func duration(a s.Date, b *s.Date) string {
	parse := func(d s.Date) (time.Time, error) {
		v := string(d)
		if len(v) >= 7 {
			return time.Parse("2006-01", v[:7])
		}
		return time.Time{}, fmt.Errorf("unknown month")
	}
	from, e := parse(a)
	if e != nil {
		return ""
	}
	to := time.Now().UTC()
	if b != nil {
		to, e = parse(*b)
		if e != nil {
			return ""
		}
	}
	m := (to.Year()-from.Year())*12 + int(to.Month()-from.Month())
	if m < 0 {
		return ""
	}
	parts := []string{}
	if m/12 > 0 {
		parts = append(parts, fmt.Sprintf("%d year%s", m/12, plural(m/12)))
	}
	if m%12 > 0 || m == 0 {
		parts = append(parts, fmt.Sprintf("%d month%s", m%12, plural(m%12)))
	}
	return strings.Join(parts, " ")
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
