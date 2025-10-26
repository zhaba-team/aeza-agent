package message

import "time"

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

type DnsResponse struct {
	A    []string `json:"a"`
	AAAA []string `json:"aaaa"`
	MX   []string `json:"mx"`
	NS   []string `json:"ns"`
	TXT  []string `json:"txt"`
}

type TracerouteResponse struct {
	Distances []int             `json:"distance"`
	Ips       []string          `json:"ips"`
	Rtts      [][]time.Duration `json:"rtts"`
}

type FullCheckResponse struct {
	PingResponse *PingResponse `json:"ping"`
	HttpResponse *HttpResponse `json:"http"`
	DnsResponse  *DnsResponse  `json:"dns"`
}
