package realtime

// ClientMessage is what clients may send. The first message must be "auth".
type ClientMessage struct {
	Type  string `json:"type"`
	Token string `json:"token,omitempty"`
}
