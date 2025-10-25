package check

import (
	"encoding/json"
	"fmt"

	"sourcecraft.dev/zhaba-team/aeza-agent/pkg/message"
)

func Check(mess *message.ReadMessage) (*message.PushMessage, error) {
	pushMessage := new(message.PushMessage)

	if mess == nil {
		return nil, fmt.Errorf("message is nil")
	}

	switch mess.Type {
	case "http":
		if mess.Address == "" {
			return nil, fmt.Errorf("address is empty")
		}

		response, err := Get(mess.Address)
		if err != nil {
			return nil, err
		}

		jsonData, err := json.Marshal(response)
		if err != nil {
			return nil, err
		}

		pushMessage.Content = string(jsonData)
		pushMessage.Type = message.Positive

		return pushMessage, nil
	default:
		return nil, fmt.Errorf("unknown message type: %s", mess.Type)
	}
}
