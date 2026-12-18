package chats

type ListOptions struct {
	SortBy    string
	SortOrder string
	Merge     *bool
	Limit     *int
	Offset    *int
}

type MessageOptions struct {
	DownloadMedia          *bool
	DownloadMediaMIMETypes []string
	Merge                  *bool
}

type ListMessagesOptions struct {
	MessageOptions
	SortBy       string
	SortOrder    string
	Limit        *int
	Offset       *int
	TimestampLTE *int64
	TimestampGTE *int64
	FromMe       *bool
	Ack          string
}
