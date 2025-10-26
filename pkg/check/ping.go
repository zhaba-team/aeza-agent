package check

import (
	"strings"

	"github.com/prometheus-community/pro-bing"
	"sourcecraft.dev/zhaba-team/aeza-agent/pkg/message"
)

const (
	CountRequest = 4
)

func Ping(url string) (*message.PingResponse, error) {
	currentUrl, err := ExecuteUrl(url)
	if err != nil {
		return nil, err
	}

	currentUrl = removeHTTPPrefix(currentUrl)

	pinger, err := probing.NewPinger(currentUrl)
	if err != nil {
		return nil, err
	}
	pinger.Count = CountRequest
	err = pinger.Run()
	if err != nil {
		return nil, err
	}

	stats := pinger.Statistics()

	return &message.PingResponse{
		Count:        CountRequest,
		SuccessCount: stats.PacketsSent,
		RTTMin:       stats.MinRtt.Minutes(),
		RTTMax:       stats.MaxRtt.Minutes(),
		RTTAvg:       stats.AvgRtt.Seconds(),
	}, nil
}

func removeHTTPPrefix(url string) string {
	if strings.HasPrefix(url, "http://") {
		return strings.TrimPrefix(url, "http://")
	}

	if strings.HasPrefix(url, "https://") {
		return strings.TrimPrefix(url, "https://")
	}

	return url
}
