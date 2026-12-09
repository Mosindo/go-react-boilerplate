package realtime

// authMessage is the first frame a client must send after connecting. The
// token travels in the message body rather than the URL so it never ends up
// in access logs or proxies.
type authMessage struct {
	Type  string `json:"type"`
	Token string `json:"token"`
}

type controlMessage struct {
	Type string `json:"type"`
}
