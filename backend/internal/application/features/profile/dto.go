package profile

import (
	"github.com/Nikoo-Asadnejad/portfolio/backend/internal/application/readmodel"
)

type Profile struct {
	Name          string          `json:"name"`
	LocalizedName string          `json:"localizedName,omitempty"`
	Title         string          `json:"title"`
	Summary       string          `json:"summary"`
	Image         readmodel.Image `json:"image"`
	Email         string          `json:"email,omitempty"`
	Phone         string          `json:"phone,omitempty"`
	Location      string          `json:"location,omitempty"`
}
