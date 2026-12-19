package labels

// Label describes a WhatsApp label or list and its color.
type Label struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Color    int    `json:"color"`
	ColorHex string `json:"colorHex"`
	Type     *int   `json:"type,omitempty"`
	IsActive *bool  `json:"isActive,omitempty"`
}

// LabelRequest supplies a label name and an optional color by hex code or palette number.
// Set Color to a pointer to zero to select palette color 0.
type LabelRequest struct {
	Name     string `json:"name"`
	ColorHex string `json:"colorHex,omitempty"`
	Color    *int   `json:"color,omitempty"`
}

// SetLabelsRequest contains the full set of labels to assign to a chat.
type SetLabelsRequest struct {
	Labels []LabelID `json:"labels"`
}

// LabelID identifies a label to assign to a chat.
type LabelID struct {
	ID string `json:"id"`
}
