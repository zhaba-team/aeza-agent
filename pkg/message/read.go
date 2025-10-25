package message

type ReadMessage struct {
	Id      string `json:"id"`
	Address string `json:"address"`
	Type    string `json:"type"`
}
