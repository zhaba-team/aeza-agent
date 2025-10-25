package check

import (
	"io"
	"io/ioutil"
	"net/http"
	"strings"
	"time"

	"sourcecraft.dev/zhaba-team/aeza-agent/pkg/message"
)

type HttpResponse struct {
	Status       int               `json:"status"`
	Headers      map[string]string `json:"headers"`
	TimeResponse int64             `json:"time_response"`
}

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
