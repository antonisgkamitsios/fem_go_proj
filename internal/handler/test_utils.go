package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"panagia/internal/data"
	"strings"
	"testing"

	"golang.org/x/exp/maps"
)

type testServer struct {
	*httptest.Server
}

type TestResponse struct {
	Status int
	Header http.Header
	Body   string
}

func NewTestServer(t *testing.T, h http.Handler) *testServer {
	ts := httptest.NewServer(h)

	t.Cleanup(func() {
		ts.Close()
	})

	return &testServer{ts}
}

func (ts *testServer) fireRequest(t *testing.T, method string, urlPath string, payload io.Reader, headers http.Header) TestResponse {
	req, err := http.NewRequest(method, ts.URL+urlPath, payload)
	if err != nil {
		t.Fatal(err)
	}

	for key, value := range headers {
		req.Header[key] = value
	}

	res, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}

	body = bytes.TrimSpace(body)

	return TestResponse{
		Status: res.StatusCode,
		Header: res.Header,
		Body:   string(body),
	}
}

func (ts *testServer) Get(t *testing.T, urlPath string, headers http.Header) TestResponse {
	return ts.fireRequest(t, http.MethodGet, urlPath, nil, headers)
}

func (ts *testServer) Post(t *testing.T, urlPath string, payload io.Reader, headers http.Header) TestResponse {
	return ts.fireRequest(t, http.MethodPost, urlPath, payload, headers)
}

func (ts *testServer) Patch(t *testing.T, urlPath string, payload io.Reader, headers http.Header) TestResponse {
	return ts.fireRequest(t, http.MethodPatch, urlPath, payload, headers)
}

func (ts *testServer) Delete(t *testing.T, urlPath string, payload io.Reader, headers http.Header) TestResponse {
	return ts.fireRequest(t, http.MethodDelete, urlPath, payload, headers)
}

func (ts *testServer) LoginUser(t *testing.T, username, password string) string {
	input := fmt.Sprintf(`{"username":"%s", "password":"%s"}`, username, password)

	res := ts.Post(t, "/tokens/authentication", strings.NewReader(input), nil)

	var token data.Token
	ParseBody(t, []byte(res.Body), "token", &token)

	return token.PlainText
}

func ParseBody[T any](t *testing.T, body []byte, key string, dst *T) {
	var resp = map[string]T{
		key: *dst,
	}

	err := json.Unmarshal(body, &resp)
	if err != nil {
		t.Fatal(err)
	}

	_, exists := resp[key]
	if !exists {
		t.Fatalf(`tried to parse :"%s". The keys got are %v`, key, maps.Keys(resp))
	}

	*dst = resp[key]
}
