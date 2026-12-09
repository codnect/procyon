// Copyright 2025 Codnect
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package io

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewURLResource_NilURL(t *testing.T) {
	// given
	var resourceUrl *url.URL

	// when & then
	require.PanicsWithValue(t, "nil url", func() {
		NewURLResource(resourceUrl)
	})
}

func TestURLResource_Name(t *testing.T) {

	testCases := []struct {
		name string
		url  string

		wantName string
	}{
		{
			name:     "host only without trailing slash",
			url:      "http://localhost:8080",
			wantName: "localhost:8080",
		},
		{
			name:     "host only with trailing slash",
			url:      "http://localhost:8080/",
			wantName: "localhost:8080",
		},
		{
			name:     "host only with multiple trailing slashes",
			url:      "http://localhost:8080///",
			wantName: "localhost:8080",
		},
		{
			name:     "path",
			url:      "http://localhost:8080/resources/procyon.yaml",
			wantName: "procyon.yaml",
		},
		{
			name:     "path with multiple trailing slashes",
			url:      "http://localhost:8080/resources///",
			wantName: "resources",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			resourceUrl, urlErr := url.Parse(tc.url)
			require.NoError(t, urlErr)

			urlResource := NewURLResource(resourceUrl)

			// when
			name := urlResource.Name()

			// then
			require.Equal(t, tc.wantName, name)
		})
	}
}

func TestURLResource_Location(t *testing.T) {
	// given
	resourceUrl, urlErr := url.Parse("http://localhost:8080/resources/procyon.yaml")
	require.NoError(t, urlErr)

	urlResource := NewURLResource(resourceUrl)

	// when
	location := urlResource.Location()

	// then
	require.Equal(t, "http://localhost:8080/resources/procyon.yaml", location)
}

func TestURLResource_Exists(t *testing.T) {

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/resources/procyon.yaml":
			w.WriteHeader(http.StatusOK)
		case "/resources/no-content.yaml":
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	testServer := httptest.NewServer(handler)
	defer testServer.Close()

	testCases := []struct {
		name string
		url  string

		wantResult bool
	}{
		{
			name:       "resource exists",
			url:        fmt.Sprintf("%s/resources/procyon.yaml", testServer.URL),
			wantResult: true,
		},
		{
			name:       "resource exists with 204 status",
			url:        fmt.Sprintf("%s/resources/no-content.yaml", testServer.URL),
			wantResult: true,
		},
		{
			name:       "resource does not exist",
			url:        fmt.Sprintf("%s/resources/unknown.yaml", testServer.URL),
			wantResult: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			resourceUrl, urlErr := url.Parse(tc.url)
			require.NoError(t, urlErr)

			urlResource := NewURLResource(resourceUrl)

			// when
			exists := urlResource.Exists()

			// then
			require.Equal(t, tc.wantResult, exists)
		})
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type trackingReadCloser struct {
	closed bool
}

func (t *trackingReadCloser) Read(_ []byte) (int, error) {
	return 0, io.EOF
}

func (t *trackingReadCloser) Close() error {
	t.closed = true
	return nil
}

func TestURLResource_Exists_ClosesResponseBody(t *testing.T) {
	testCases := []struct {
		name           string
		statusCode     int
		nilBody        bool
		requestErr     error
		wantResult     bool
		wantBodyClosed bool
	}{
		{
			name:           "200 OK closes body and returns true",
			statusCode:     http.StatusOK,
			wantResult:     true,
			wantBodyClosed: true,
		},
		{
			name:           "201 Created closes body and returns true",
			statusCode:     http.StatusCreated,
			wantResult:     true,
			wantBodyClosed: true,
		},
		{
			name:           "204 No Content closes body and returns true",
			statusCode:     http.StatusNoContent,
			wantResult:     true,
			wantBodyClosed: true,
		},
		{
			name:           "300 Multiple Choices closes body and returns false",
			statusCode:     http.StatusMultipleChoices,
			wantResult:     false,
			wantBodyClosed: true,
		},
		{
			name:           "404 Not Found closes body and returns false",
			statusCode:     http.StatusNotFound,
			wantResult:     false,
			wantBodyClosed: true,
		},
		{
			name:           "500 Internal Server Error closes body and returns false",
			statusCode:     http.StatusInternalServerError,
			wantResult:     false,
			wantBodyClosed: true,
		},
		{
			name:       "nil body does not panic",
			statusCode: http.StatusOK,
			nilBody:    true,
			wantResult: true,
		},
		{
			name:       "request error returns false",
			requestErr: errors.New("network error"),
			wantResult: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			resourceUrl, urlErr := url.Parse("http://example.com/resources/procyon.yaml")
			require.NoError(t, urlErr)

			body := &trackingReadCloser{}
			urlResource := NewURLResource(resourceUrl)
			urlResource.httpClient = &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					require.Equal(t, http.MethodHead, req.Method)

					if tc.requestErr != nil {
						return nil, tc.requestErr
					}

					resp := &http.Response{
						StatusCode: tc.statusCode,
					}
					if !tc.nilBody {
						resp.Body = body
					}
					return resp, nil
				}),
			}

			// when
			exists := urlResource.Exists()

			// then
			require.Equal(t, tc.wantResult, exists)
			require.Equal(t, tc.wantBodyClosed, body.closed)
		})
	}
}

func TestURLResource_Reader(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/resources/procyon.yaml" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("anyData"))
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	})

	testServer := httptest.NewServer(handler)
	defer testServer.Close()

	closedServer := httptest.NewServer(nil)
	closedServerUrl := closedServer.URL
	closedServer.Close()

	testCases := []struct {
		name            string
		url             string
		wantErr         string
		wantErrContains string
		wantData        []byte
	}{
		{
			name:    "resource does not exist",
			url:     fmt.Sprintf("%s/resources/unknown.yaml", testServer.URL),
			wantErr: fmt.Sprintf("read url resource %q: unexpected status code 404", fmt.Sprintf("%s/resources/unknown.yaml", testServer.URL)),
		},
		{
			name:     "valid url resource",
			url:      fmt.Sprintf("%s/resources/procyon.yaml", testServer.URL),
			wantData: []byte("anyData"),
		},
		{
			name:            "no host",
			url:             fmt.Sprintf("%s/resources/procyon.yaml", closedServerUrl),
			wantErrContains: fmt.Sprintf("read url resource %q:", fmt.Sprintf("%s/resources/procyon.yaml", closedServerUrl)),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			resourceUrl, urlErr := url.Parse(tc.url)
			require.NoError(t, urlErr)

			res := NewURLResource(resourceUrl)

			// when
			reader, err := res.Reader()

			// then
			if tc.wantErr != "" || tc.wantErrContains != "" {
				require.Nil(t, reader)
				require.Error(t, err)
				if tc.wantErr != "" {
					require.EqualError(t, err, tc.wantErr)
				}
				if tc.wantErrContains != "" {
					require.ErrorContains(t, err, tc.wantErrContains)
				}
				return
			}

			require.NoError(t, err)
			require.NotNil(t, reader)
			defer func() {
				require.NoError(t, reader.Close())
			}()

			data, readErr := io.ReadAll(reader)
			require.NoError(t, readErr)
			require.Equal(t, tc.wantData, data)
		})
	}
}

func TestURLResource_URL(t *testing.T) {
	// given
	resourceUrl, urlErr := url.Parse("http://localhost:8080/resources/procyon.yaml")
	require.NoError(t, urlErr)

	urlResource := NewURLResource(resourceUrl)

	// when
	result := urlResource.URL()

	// then
	require.Equal(t, resourceUrl, result)
}
