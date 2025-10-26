package message

type TypeResult string

const (
	Positive TypeResult = "positive"
	Negative TypeResult = "negative"
)

type PushMessage struct {
	Content string     `json:"content"`
	AgentId string     `json:"agent_id"`
	TaskId  string     `json:"task_id"`
	Type    TypeResult `json:"type"`
}

type HttpResponse struct {
	Status   int               `json:"status"`
	Headers  map[string]string `json:"headers"`
	Duration int64             `json:"time_response"`
	Body     string            `json:"body"`
}

type PingResponse struct {
	Count        int     `json:"count"`
	SuccessCount int     `json:"success_count"`
	RTTMin       float64 `json:"rtt_min"`
	RTTMax       float64 `json:"rtt_max"`
	RTTAvg       float64 `json:"rtt_avg"`
}
