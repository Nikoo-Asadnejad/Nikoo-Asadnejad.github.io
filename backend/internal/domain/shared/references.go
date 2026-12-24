package shared

// PatchReferences preserves existing order and appends newly selected IDs. Add/remove are idempotent.
func PatchReferences(current, add, remove []ID) ([]ID, error) {
	if len(add) > 100 || len(remove) > 100 {
		return nil, Invalid("at most 100 IDs per operation")
	}
	if !UniqueIDs(add) || !UniqueIDs(remove) {
		return nil, Invalid("duplicate or invalid reference")
	}
	removing := map[ID]bool{}
	for _, id := range remove {
		removing[id] = true
	}
	for _, id := range add {
		if removing[id] {
			return nil, Invalid("reference cannot be added and removed together")
		}
	}
	out := make([]ID, 0, len(current)+len(add))
	seen := map[ID]bool{}
	for _, id := range current {
		if !removing[id] {
			out = append(out, id)
			seen[id] = true
		}
	}
	for _, id := range add {
		if !seen[id] {
			out = append(out, id)
			seen[id] = true
		}
	}
	return out, nil
}
