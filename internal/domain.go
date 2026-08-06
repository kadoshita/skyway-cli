package internal

// Domain types shared by the Channel and Room JSON-RPC clients.
// Room API keeps the same member/publication/subscription shape as Channel
// API, so we put the types in one place instead of duplicating them per
// client file.

type Member struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Subtype  string `json:"subtype"`
	Metadata string `json:"metadata"`
}

type Publication struct {
	Id                string `json:"id"`
	PublisherId       string `json:"publisherId"`
	ContentType       string `json:"contentType"`
	IsEnabled         bool   `json:"isEnabled"`
	OriginId          string `json:"originId"`
	OriginPublisherId string `json:"originPublisherId"`
	Metadata          string `json:"metadata"`
}

type Subscription struct {
	Id            string `json:"id"`
	PublicationId string `json:"publicationId"`
	SubscriberId  string `json:"subscriberId"`
}
