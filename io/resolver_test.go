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
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDefaultResourceResolver_Resolve(t *testing.T) {

	testCases := []struct {
		name     string
		ctx      context.Context
		location string

		wantErr      error
		wantName     string
		wantLocation string
	}{
		{
			name:     "empty location",
			location: "",
			wantErr:  errors.New("resolve resource \"\": empty or blank location"),
		},
		{
			name:     "blank location",
			location: "   ",
			wantErr:  errors.New("resolve resource \"   \": empty or blank location"),
		},
		{
			name:     "invalid url",
			location: "http://local host:8080/resources/procyon.yaml",
			wantErr:  errors.New("resolve resource \"http://local host:8080/resources/procyon.yaml\": parse \"http://local host:8080/resources/procyon.yaml\": invalid character \" \" in host name"),
		},
		{
			name:     "http url without host",
			location: "http://",
			wantErr:  errors.New("resolve resource \"http://\": missing host"),
		},
		{
			name:     "https url without host",
			location: "https:///resources/procyon.yaml",
			wantErr:  errors.New("resolve resource \"https:///resources/procyon.yaml\": missing host"),
		},
		{
			name:     "http opaque url without host",
			location: "http:resources/procyon.yaml",
			wantErr:  errors.New("resolve resource \"http:resources/procyon.yaml\": missing host"),
		},
		{
			name:     "file scheme without path",
			location: "file:",
			wantErr:  errors.New("resolve resource \"file:\": empty file location"),
		},
		{
			name:     "file scheme blank path",
			location: "file:   ",
			wantErr:  errors.New("resolve resource \"file:   \": empty file location"),
		},
		{
			name:     "file scheme double-slash without path",
			location: "file://",
			wantErr:  errors.New("resolve resource \"file://\": empty file location"),
		},
		{
			name:         "path without scheme",
			location:     "resources/procyon.yaml",
			wantName:     "procyon.yaml",
			wantLocation: "resources/procyon.yaml",
		},
		{
			name:         "path with file scheme (single-colon syntax)",
			location:     "file:resources/procyon.yaml",
			wantName:     "procyon.yaml",
			wantLocation: "resources/procyon.yaml",
		},
		{
			name:         "path with file scheme (double-slash syntax)",
			location:     "file://resources/procyon.yaml",
			wantName:     "procyon.yaml",
			wantLocation: "resources/procyon.yaml",
		},
		{
			name:         "path with http scheme",
			location:     "http://localhost:8080/resources/procyon.yaml",
			wantName:     "procyon.yaml",
			wantLocation: "http://localhost:8080/resources/procyon.yaml",
		},
		{
			name:         "path with https scheme",
			location:     "https://localhost:8080/resources/procyon.yaml",
			wantName:     "procyon.yaml",
			wantLocation: "https://localhost:8080/resources/procyon.yaml",
		},
		{
			name:     "unsupported scheme",
			location: "ftp://localhost:8080/resources/procyon.yaml",
			wantErr:  errors.New("resolve resource \"ftp://localhost:8080/resources/procyon.yaml\": unsupported scheme \"ftp\""),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			resolver := NewDefaultResourceResolver()

			// when
			resource, err := resolver.Resolve(tc.ctx, tc.location)

			// then
			if tc.wantErr != nil {
				require.Nil(t, resource)

				require.Error(t, err)
				require.EqualError(t, err, tc.wantErr.Error())
				return
			}

			require.NotNil(t, resource)
			assert.Equal(t, tc.wantName, resource.Name())
			assert.Equal(t, tc.wantLocation, resource.Location())
		})
	}
}
