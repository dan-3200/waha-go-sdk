package contacts

type ListOptions struct {
	SortBy    string
	SortOrder string
	Limit     *int
	Offset    *int
}

type ProfilePictureOptions struct {
	Refresh *bool
}

type ContactRequest struct {
	Session   string `json:"session"`
	ContactID string `json:"contactId"`
}

type UpdateRequest struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

type NumberExistResult struct {
	NumberExists bool    `json:"numberExists"`
	ChatID       *string `json:"chatId"`
	PN           *string `json:"pn"`
}

type Result struct {
	Success bool `json:"success"`
}

// ListLIDsOptions controls pagination for the list of known LID mappings.
type ListLIDsOptions struct {
	Limit  *int
	Offset *int
}

// LIDMapping pairs a linked ID with a phone-number chat ID. Either field may be absent.
type LIDMapping struct {
	LID *string `json:"lid"`
	PN  *string `json:"pn"`
}

// LIDCountResponse reports the number of linked IDs known to a session.
type LIDCountResponse struct {
	Count int `json:"count"`
}
