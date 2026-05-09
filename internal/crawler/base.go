package crawler

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math"
	"net"
	"net/http"
	"time"
)

const (
	defaultMaxRetries	= 10
	defaultInitialWait	= 1 * time.Second
	defaultMaxWait	= 60 * time.Second
)

func setRequestHeaders(req *http.Request) *http.Request {
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,ko;q=0.8,ja;q=0.7,en;q=0.6")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Referer", "https://quote.eastmoney.com/center/gridlist.html")
	req.Header.Set("Sec-Fetch-Dest", "script")
	req.Header.Set("Sec-Fetch-Mode", "no-cors")
	req.Header.Set("Sec-Fetch-Site", "same-site")
	req.Header.Set("User-Agent", "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36")
	req.Header.Set("sec-ch-ua", `"Chromium";v="146", "Not-A.Brand";v="24", "Google Chrome";v="146"`)
	req.Header.Set("sec-ch-ua-mobile", "?0")
	req.Header.Set("sec-ch-ua-platform", `"Linux"`)

	req.Header.Set("Cookie", "qgqp_b_id=0bfcbb4b72fcf25121aaa443295c14b8; st_nvi=fvIqqkOQkh4sTAXCIU0c731fb; nid18=0a904b7f539aa92999e44a5549a61695; nid18_create_time=1777264053497; gviem=SMvDJqdMmFdDidC0AgLjP1f70; gviem_create_time=1777264053497; wsc_checkuser_ok=1")

	return req
}

func requestData(ctx context.Context, method string, url string, query string, body io.Reader) ([]byte, error) {

	var bodyBytes []byte
	var err error
	if body != nil {
		bodyBytes, err = io.ReadAll(body)
		if err != nil {
			return nil, err
		}
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	var lastErr error
	var resp *http.Response

	for attempt := 0; attempt <= defaultMaxRetries; attempt++ {

		var reqBody io.Reader
		if bodyBytes != nil {
			reqBody = bytes.NewReader(bodyBytes)
		}

		req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
		if err != nil {
			lastErr = err

			break
		}

		req.URL.RawQuery = query
		req = setRequestHeaders(req)

		resp, err = client.Do(req)
		if err == nil {

			if resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {

				defer resp.Body.Close()
				return io.ReadAll(resp.Body)
			}

			lastErr = &httpError{StatusCode: resp.StatusCode, Status: resp.Status}

			_ = resp.Body.Close()
		} else {

			if !isRetryableError(err) {
				lastErr = err
				break
			}
			lastErr = err
		}

		if attempt == defaultMaxRetries {
			break
		}

		waitTime := time.Duration(math.Pow(2, float64(attempt))) * defaultInitialWait
		if waitTime > defaultMaxWait {
			waitTime = defaultMaxWait
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(waitTime):
		}
	}

	return nil, lastErr
}

type httpError struct {
	StatusCode	int
	Status	string
}

func (e *httpError) Error() string {
	return "http request failed with status: " + e.Status
}

func isRetryableError(err error) bool {

	if err == nil {
		return false
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}

	return true
}
