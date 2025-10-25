package message

type PushMessage struct {
	HttpResponse *HttpResponse `json:"http_response"`
}

type HttpResponse struct {
	Status   int               `json:"status"`
	Headers  map[string]string `json:"headers"`
	Duration int64             `json:"time_response"`
	Body     string            `json:"body"`
}
