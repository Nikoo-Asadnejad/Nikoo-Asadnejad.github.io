package command

import (
	"bytes"
	"encoding/json"
	s "github.com/Nikoo-Asadnejad/portfolio/backend/internal/domain/shared"
)

// MergeFields applies a flat JSON merge patch to an explicit use-case DTO, never to a domain root.
func MergeFields[T any](current T, patch map[string]json.RawMessage) (T, error) {
	if len(patch) == 0 {
		return current, s.Invalid("empty patch")
	}
	b, e := json.Marshal(current)
	if e != nil {
		return current, e
	}
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(b, &fields)
	for k, v := range patch {
		if _, ok := fields[k]; !ok {
			return current, s.Invalid("unknown patch field: " + k)
		}
		fields[k] = v
	}
	b, e = json.Marshal(fields)
	if e != nil {
		return current, e
	}
	var out T
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if e = d.Decode(&out); e != nil {
		return current, s.Invalid("invalid patch field value")
	}
	return out, nil
}
