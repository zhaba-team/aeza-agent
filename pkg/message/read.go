package message

type ReadMessage struct {
	Domain string `json:"domain"`
	Type   string `json:"type"`
}
