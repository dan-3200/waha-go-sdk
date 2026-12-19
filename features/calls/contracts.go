package calls

// RejectRequest identifies an incoming call by its sender and call ID.
type RejectRequest struct {
	From string `json:"from"`
	ID   string `json:"id"`
}
