package check

import (
	"io"
	"io/ioutil"
	"net"
	"net/http"
	"strings"
	"time"

	"sourcecraft.dev/zhaba-team/aeza-agent/pkg/message"
)

func Get(url string) (*message.HttpResponse, error) {
	currentUrl, err := ExecuteUrl(url)
	if err != nil {
		return nil, err
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	startTime := time.Now()

	resp, err := client.Get(currentUrl)
	if err != nil {
		return nil, err
	}
	defer func(Body io.ReadCloser) {
		err = Body.Close()
		if err != nil {
			panic(err)
		}
	}(resp.Body)

	responseTime := time.Since(startTime)

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	headers := make(map[string]string)
	for key, values := range resp.Header {
		if len(values) > 0 {
			headers[key] = strings.Join(values, ", ")
		}
	}

	return &message.HttpResponse{
		Status:   resp.StatusCode,
		Headers:  headers,
		Body:     string(body),
		Duration: responseTime.Milliseconds(),
	}, nil
}

func Tcp(url string) (*message.HttpResponse, error) {
	currentUrl, err := ExecuteUrl(url)
	if err != nil {
		return nil, err
	}

	currentUrl = removeHTTPPrefix(currentUrl)

	if !strings.Contains(currentUrl, ":") {
		currentUrl = currentUrl + ":80"
	}

	startTime := time.Now()

	conn, err := net.DialTimeout("tcp", currentUrl, 10*time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	responseTime := time.Since(startTime)

	return &message.HttpResponse{
		Status:   200,
		Headers:  make(map[string]string),
		Body:     "",
		Duration: responseTime.Milliseconds(),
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
