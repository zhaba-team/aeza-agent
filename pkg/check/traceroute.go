package check

import (
	"net"

	"github.com/pixelbender/go-traceroute/traceroute"
	"sourcecraft.dev/zhaba-team/aeza-agent/pkg/message"
)

func Traceroute(url string) (*message.TracerouteResponse, error) {
	currentUrl, err := ExecuteUrl(url)
	if err != nil {
		return nil, err
	}

	currentUrl = removeHTTPPrefix(currentUrl)

	hops, err := traceroute.Trace(net.ParseIP(currentUrl))
	if err != nil {
		return nil, err
	}

	trace := new(message.TracerouteResponse)

	for _, h := range hops {
		for _, n := range h.Nodes {
			trace.Distances = append(trace.Distances, h.Distance)
			trace.Ips = append(trace.Ips, n.IP.String())
			trace.Rtts = append(trace.Rtts, n.RTT)
		}
	}

	return trace, nil
}
