package check

import (
	"encoding/json"
	"fmt"

	"sourcecraft.dev/zhaba-team/aeza-agent/pkg/message"
)

func Check(mess *message.ReadMessage) (*message.PushMessage, error) {
	var err error
	var response any

	fullResponse := new(message.FullCheckResponse)
	pushMessage := new(message.PushMessage)

	if mess == nil {
		return nil, fmt.Errorf("message is nil")
	}

	if mess.Address == "" {
		return nil, fmt.Errorf("address is empty")
	}

	switch mess.Type {
	case "http":
		response, err = Get(mess.Address)
		if err != nil {
			return nil, err
		}
	case "ping":
		response, err = Ping(mess.Address)
		if err != nil {
			return nil, err
		}
	case "tcp":
		response, err = Tcp(mess.Address)
		if err != nil {
			return nil, err
		}
	case "dns":
		response, err = Dns(mess.Address)
		if err != nil {
			return nil, err
		}
	case "traceroute":
		response, err = Traceroute(mess.Address)
		if err != nil {
			return nil, err
		}
	case "fullcheck":
		responsePing, err := Ping(mess.Address)
		if err == nil {
			fullResponse.PingResponse = responsePing
		}

		responseGet, err := Get(mess.Address)
		if err == nil {
			fullResponse.HttpResponse = responseGet
		}

		responseDns, err := Dns(mess.Address)
		if err == nil {
			fullResponse.DnsResponse = responseDns
		}

		response = fullResponse
	default:
		return nil, fmt.Errorf("unknown message type: %s", mess.Type)
	}

	jsonData, err := json.Marshal(response)
	if err != nil {
		return nil, err
	}

	pushMessage.Content = string(jsonData)
	pushMessage.Type = message.Positive

	return pushMessage, nil
}
