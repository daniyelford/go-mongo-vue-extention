package answering

type Voice struct {
	BaseModel   `bson:",inline"`
	FileDetails *VoiceFileDetails `bson:"file_details,omitempty" json:"file_details,omitempty"`
	Text        string            `bson:"text" json:"text"`
	Type        string            `bson:"type" json:"type"`
	Keywords    []string          `bson:"keywords,omitempty" json:"keywords,omitempty"`
	Variables   map[string]any    `bson:"variables,omitempty" json:"variables,omitempty"`
}

type VoiceFileDetails struct {
	Name     string   `bson:"name" json:"name"`
	Duration *float64 `bson:"duration,omitempty" json:"duration,omitempty"`
	Runtime  int64    `bson:"runtime" json:"runtime"`
	Path     *string  `bson:"path,omitempty" json:"path,omitempty"`
}
