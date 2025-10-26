package check

import (
	"net"
	"strconv"

	"sourcecraft.dev/zhaba-team/aeza-agent/pkg/message"
)

func Dns(url string) (*message.DnsResponse, error) {
	currentUrl, err := ExecuteUrl(url)
	if err != nil {
		return nil, err
	}

	currentUrl = removeHTTPPrefix(currentUrl)

	dnsResponse := new(message.DnsResponse)

	ips, err := net.LookupIP(currentUrl)
	if err == nil {
		for _, ip := range ips {
			if ip.To4() != nil {
				dnsResponse.A = append(dnsResponse.A, ip.String())
			}

			if ip.To16() != nil {
				dnsResponse.AAAA = append(dnsResponse.AAAA, ip.String())
			}
		}
	}

	mxs, err := net.LookupMX(currentUrl)
	if err == nil {
		for _, mx := range mxs {
			field := mx.Host + ":" + strconv.Itoa(int(mx.Pref))

			dnsResponse.MX = append(dnsResponse.MX, field)
		}
	}

	nss, err := net.LookupNS(currentUrl)
	if err == nil {
		for _, ns := range nss {
			dnsResponse.NS = append(dnsResponse.NS, ns.Host)
		}
	}

	txts, err := net.LookupTXT(currentUrl)
	if err == nil {
		for _, txt := range txts {
			dnsResponse.TXT = append(dnsResponse.TXT, txt)
		}
	}

	return dnsResponse, nil
}
