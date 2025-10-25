package check

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

const (
	HTTP  = "http://"
	HTTPS = "https://"
)

func ExecuteUrl(target string) (string, error) {
	if IsIP(target) {
		return HTTP + target, nil
	}

	if !strings.HasPrefix(target, HTTP) && !strings.HasPrefix(target, HTTPS) {
		target = HTTPS + target
	}

	parsedURL, err := url.Parse(target)
	if err != nil {
		return "", fmt.Errorf("invalid URL: %v", err)
	}

	return parsedURL.String(), nil
}

func IsIP(target string) bool {
	trial := net.ParseIP(target)
	if trial.To4() == nil {
		return false
	}

	return true
}
