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
