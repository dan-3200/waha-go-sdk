package messages

type StickerRequest struct {
	ChatRequest
	File    File   `json:"file"`
	ReplyTo string `json:"reply_to,omitempty"`
}

type LinkCustomPreviewRequest struct {
	ChatRequest
	Text                   string          `json:"text"`
	Preview                LinkPreviewData `json:"preview"`
	ReplyTo                string          `json:"reply_to,omitempty"`
	LinkPreviewHighQuality *bool           `json:"linkPreviewHighQuality,omitempty"`
}

type LinkPreviewData struct {
	URL         string            `json:"url"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Image       *LinkPreviewImage `json:"image,omitempty"`
}

// LinkPreviewImage takes either a URL or Base64-encoded image data.
type LinkPreviewImage struct {
	URL  string `json:"url,omitempty"`
	Data string `json:"data,omitempty"`
}

type ListRequest struct {
	ChatRequest
	Message ListMessage `json:"message"`
	ReplyTo string      `json:"reply_to,omitempty"`
}

type ListMessage struct {
	Title       string        `json:"title"`
	Description string        `json:"description,omitempty"`
	Footer      string        `json:"footer,omitempty"`
	Button      string        `json:"button"`
	Sections    []ListSection `json:"sections"`
}

type ListSection struct {
	Title string    `json:"title"`
	Rows  []ListRow `json:"rows"`
}

type ListRow struct {
	Title       string `json:"title"`
	RowID       string `json:"rowId"`
	Description string `json:"description,omitempty"`
}

type PollRequest struct {
	ChatRequest
	Poll    Poll   `json:"poll"`
	ID      string `json:"id,omitempty"`
	ReplyTo string `json:"reply_to,omitempty"`
}

type Poll struct {
	Name            string   `json:"name"`
	Options         []string `json:"options"`
	MultipleAnswers bool     `json:"multipleAnswers"`
}

type PollVoteRequest struct {
	ChatRequest
	PollMessageID string   `json:"pollMessageId"`
	PollServerID  *int64   `json:"pollServerId,omitempty"`
	Votes         []string `json:"votes"`
}

type ContactVCardRequest struct {
	ChatRequest
	Contacts []VCardContact `json:"contacts"`
	ID       string         `json:"id,omitempty"`
	ReplyTo  string         `json:"reply_to,omitempty"`
}

// VCardContact takes either a complete vCard or a full name and phone number.
type VCardContact struct {
	VCard        string `json:"vcard,omitempty"`
	FullName     string `json:"fullName,omitempty"`
	PhoneNumber  string `json:"phoneNumber,omitempty"`
	Organization string `json:"organization,omitempty"`
	WhatsAppID   string `json:"whatsappId,omitempty"`
}

type ButtonReplyRequest struct {
	ChatRequest
	ReplyTo             string `json:"replyTo,omitempty"`
	SelectedDisplayText string `json:"selectedDisplayText"`
	SelectedButtonID    string `json:"selectedButtonID"`
}

type NewMessageIDResponse struct {
	ID string `json:"id"`
}
