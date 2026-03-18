package request

import (
	"context"
	"net/http"
	"net/url"
	"sync"
	"time"

	"mlbb_backend/core/config"
)

type Request struct {
	client  *http.Client
	authKey string
}

type Option func(*Request)

func WithAuthKey(authKey string) Option {
	return func(r *Request) {
		r.authKey = authKey
	}
}

func (r *Request) Get(baseURL string, parameters map[string]string, ctx context.Context) (resp *http.Response, err error) {
	completeUrl, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}

	query := completeUrl.Query()
	for key, value := range parameters {
		query.Set(key, value)
	}
	query.Set("authkey", r.authKey)
	completeUrl.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, "GET", completeUrl.String(), nil)
	if err != nil {
		return nil, err
	}

	return r.client.Do(req)
}

func NewRequest(options ...Option) *Request {
	cfg := config.GetConfig()
	r := &Request{
		client: &http.Client{
			Timeout: time.Duration(cfg.NetworkTimeout) * time.Millisecond,
		},
	}

	for _, option := range options {
		option(r)
	}

	return r
}

var (
	instance *Request
	once     sync.Once
)

func GetInstance() *Request {
	once.Do(func() {
		instance = NewRequest(WithAuthKey(config.GetConfig().APIKey))
	})
	return instance
}
