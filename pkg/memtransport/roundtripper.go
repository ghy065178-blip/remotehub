package memtransport

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
)

type RoundTripper struct {
	Handler http.Handler
}

func NewClient(h http.Handler) *http.Client {
	return &http.Client{
		Transport: &RoundTripper{Handler: h},
	}
}

func (rt *RoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	if req.Body != nil {
		bodyBytes, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		_ = req.Body.Close()
		clone.Body = io.NopCloser(bytes.NewReader(bodyBytes))
		clone.ContentLength = int64(len(bodyBytes))
	}
	if clone.RemoteAddr == "" {
		clone.RemoteAddr = "127.0.0.1:40000"
	}

	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		rt.Handler.ServeHTTP(rec, clone)
	}()

	select {
	case <-req.Context().Done():
		<-done
		return nil, req.Context().Err()
	case <-done:
		resp := rec.Result()
		resp.Request = req
		return resp, nil
	}
}
