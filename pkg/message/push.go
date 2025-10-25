package message

type PushMessage struct {
	HttpResponse *HttpResponse `json:"http_response"`
	AgentId      string        `json:"agent_id"`
	TaskId       string        `json:"task_id"`
	Type         string        `json:"type"`
}

type HttpResponse struct {
	Status   int               `json:"status"`
	Headers  map[string]string `json:"headers"`
	Duration int64             `json:"time_response"`
	Body     string            `json:"body"`
}
