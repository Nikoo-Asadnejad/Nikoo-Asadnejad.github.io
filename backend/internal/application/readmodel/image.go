package readmodel

type Image struct {
	URL     string `json:"url"`
	AltText string `json:"altText"`
	Width   *int   `json:"width,omitempty"`
	Height  *int   `json:"height,omitempty"`
}
