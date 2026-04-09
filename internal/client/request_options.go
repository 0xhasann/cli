package client

import (
	"net/url"
	"os"

	"github.com/levigross/grequests"
)

func (c CodecraftersClient) requestOptions() *grequests.RequestOptions {
	proxies := map[string]*url.URL{}

	if v := os.Getenv("HTTP_PROXY"); v != "" {
		if u, err := url.Parse(v); err == nil {
			proxies["http"] = u
		}
	}
	if v := os.Getenv("HTTPS_PROXY"); v != "" {
		if u, err := url.Parse(v); err == nil {
			proxies["https"] = u
		}
	}

	return &grequests.RequestOptions{
		Headers: c.headers(),
		Proxies: proxies,
	}
}