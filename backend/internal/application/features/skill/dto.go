package skill

type Skill struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Level   *string `json:"level"`
	IconKey string  `json:"iconKey,omitempty"`
}
