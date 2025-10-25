package check

import (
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
		if mess.Domain == "" {
			return nil, fmt.Errorf("domain is empty")
		}

		response, err := Get(mess.Domain)
		if err != nil {
			return nil, err
		}

		pushMessage.HttpResponse = response

		return pushMessage, nil
	default:
		return nil, fmt.Errorf("unknown message type: %s", mess.Type)
	}
}
