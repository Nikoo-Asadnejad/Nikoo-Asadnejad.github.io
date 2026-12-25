package shared

import (
	"encoding/json"
	"testing"
)

func TestIntegerID(t *testing.T) {
	for _, value := range []string{"1", "2147483647"} {
		id := ParseID(value)
		if !id.Valid() || id.String() != value {
			t.Fatalf("valid ID rejected: %s", value)
		}
		encoded, err := json.Marshal(id)
		if err != nil || string(encoded) != "\""+value+"\"" {
			t.Fatalf("invalid wire ID %s %v", encoded, err)
		}
		for _, input := range []string{value, "\"" + value + "\""} {
			var decoded ID
			if err := json.Unmarshal([]byte(input), &decoded); err != nil || decoded != id {
				t.Fatalf("invalid ID decode: %s %v", input, err)
			}
		}
	}
	for _, value := range []string{"", "0", "-1", "01", "2147483648", "a", "1.5"} {
		if ParseID(value).Valid() {
			t.Fatalf("invalid ID accepted: %s", value)
		}
	}
}
