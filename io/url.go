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
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var _ Resource = (*URLResource)(nil)

// URLResource struct represents a URL-based resource.
type URLResource struct {
	url        *url.URL
	httpClient *http.Client
}

// NewURLResource function creates a new URLResource with the given URL.
func NewURLResource(url *url.URL) *URLResource {
	if url == nil {
		panic("nil url")
	}

	return &URLResource{
		url: url,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Name method returns the name of the URL resource.
// It extracts the name from the URL path.
func (u *URLResource) Name() string {
	trimmedPath := strings.TrimRight(u.url.Path, "/")
	if trimmedPath == "" {
		return u.url.Host
	}

	segments := strings.Split(trimmedPath, "/")
	return segments[len(segments)-1]
}

// Location method returns the location of the URL resource.
func (u *URLResource) Location() string {
	return u.url.String()
}

// Exists method checks if the URL resource exists by making a HEAD request.
func (u *URLResource) Exists() bool {
	resp, err := u.httpClient.Head(u.url.String())
	if err != nil || resp.StatusCode != http.StatusOK {
		return false
	}

	if resp.Body != nil {
		_ = resp.Body.Close()
	}

	return resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusMultipleChoices
}

// Reader method makes a GET request to the URL and returns an io.ReadCloser.
func (u *URLResource) Reader() (io.ReadCloser, error) {
	resp, err := u.httpClient.Get(u.url.String())
	if err != nil {
		return nil, fmt.Errorf("read url resource %q: %w", u.url.String(), err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {

		if resp.Body != nil {
			_ = resp.Body.Close()
		}

		return nil, fmt.Errorf("read url resource %q: unexpected status code %d", u.url.String(), resp.StatusCode)
	}

	return resp.Body, nil
}

// URL method returns the underlying URL of the resource.
func (u *URLResource) URL() *url.URL {
	return u.url
}
