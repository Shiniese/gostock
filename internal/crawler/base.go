package crawler

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math"
	"math/rand"
	"net"
	"net/http"
	"time"
)

const (
	defaultMaxRetries  = 10
	defaultInitialWait = 1 * time.Second
	defaultMaxWait     = 60 * time.Second
)

var client = &http.Client{
	Timeout: 10 * time.Second,
	Transport: &http.Transport{
		MaxIdleConns:        320,
		MaxIdleConnsPerHost: 32,
		IdleConnTimeout:     30 * time.Second,
	},
}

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

// 发送HTTP请求并获取响应数据，支持失败重试与指数退避策略
//
// 功能特性：
//   - 自动处理请求上下文的生命周期，支持超时和主动取消
//   - 对服务端5xx错误、Too Many Requests(429)错误、网络层面可重试错误自动重试
//   - 重试采用指数退避策略，等待时间随重试次数递增，避免打垮服务端
//   - 默认请求超时时间为10秒，超时后会终止当前请求
//
// 参数说明：
//
//	ctx:        上下文对象，用于控制请求的取消和超时，会传递到整个HTTP请求生命周期
//	method:     HTTP请求方法，支持http.MethodGet、http.MethodPost等标准HTTP方法
//	url:        请求的目标URL地址
//	query:      URL查询参数，RawQuery格式（例如"a=1&b=2"），会自动拼接到URL后
//	body:       请求体，仅对POST/PUT等需要携带请求体的方法生效，允许为nil
//
// 返回值：
//
//	[]byte: 响应体的字节数组，请求成功时返回
//	error:  错误信息，可能的错误类型包括：
//	        - 上下文取消/超时错误（ctx.Err()）
//	        - 请求构造错误
//	        - 非重试类错误/重试耗尽后最终的错误
//	        - 响应体读取错误
//	        - 自定义httpError类型（包含HTTP状态码和状态描述，对应>=500或429的返回状态）
//
// 注意事项：
//  1. 如果传入的body非空，函数会预读整个body到内存中用于重试，超大请求体需评估内存占用
//  2. 所有成功返回的响应（状态码<500且不是429）的Body会被自动关闭，无需外部处理
//  3. 重试次数由全局常量defaultMaxRetries控制，最大等待时间由defaultMaxWait控制
func requestData(ctx context.Context, method string, url string, query string, body io.Reader) ([]byte, error) {

	var bodyBytes []byte
	var err error
	if body != nil {
		bodyBytes, err = io.ReadAll(body)
		if err != nil {
			return nil, err
		}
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

		baseWait := min(time.Duration(math.Pow(2, float64(attempt)))*defaultInitialWait, defaultMaxWait)
		waitTime := time.Duration(rand.Int63n(int64(baseWait)))

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(waitTime):
		}
	}

	return nil, lastErr
}

type httpError struct {
	StatusCode int
	Status     string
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
