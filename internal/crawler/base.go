package crawler

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

const clientTimeout = 10 * time.Second
const maxRetries = 2

type RequestError struct {
	StatusCode int
	Message    string
	Err        error
}

func (e *RequestError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("request error (status=%d): %s: %v", e.StatusCode, e.Message, e.Err)
	}
	return fmt.Sprintf("request error (status=%d): %s", e.StatusCode, e.Message)
}

func (e *RequestError) Unwrap() error {
	return e.Err
}

// BuildClient creates a reusable HTTP client with a connection pool.
func BuildClient() *http.Client {
	return &http.Client{
		Timeout: clientTimeout,
		Transport: &http.Transport{
			MaxIdleConnsPerHost: 32,
		},
	}
}

func setHeaders(req *http.Request) {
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
	req.Header.Set("Cookie", "qgqp_b_id=0de8b28afaaf4a01f21ca7a977a26af1; st_nvi=xWzU6lZzYN6coXyBQBllx2214; nid18=058585a5f22c0777e008d8d7462b09a8; nid18_create_time=1782024685563; gviem=ts_8p7jnDO-khYfcgBRLYfa43; gviem_create_time=1782024685563; wsc_checkuser_ok=1")
}

// RequestData performs an HTTP GET request with retry logic.
// Returns the response body as bytes.
func RequestData(client *http.Client, url, query string) ([]byte, error) {
	fullURL := url + "?" + query

	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 500 * time.Millisecond)
		}

		req, err := http.NewRequest("GET", fullURL, nil)
		if err != nil {
			lastErr = &RequestError{StatusCode: 0, Message: "create request failed", Err: err}
			continue
		}
		setHeaders(req)

		resp, err := client.Do(req)
		if err != nil {
			lastErr = &RequestError{StatusCode: 0, Message: "request failed", Err: err}
			continue
		}

		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = &RequestError{StatusCode: resp.StatusCode, Message: "read body failed", Err: err}
			continue
		}

		if resp.StatusCode != http.StatusOK {
			lastErr = &RequestError{StatusCode: resp.StatusCode, Message: string(body)}
			continue
		}

		return body, nil
	}

	return nil, lastErr
}
