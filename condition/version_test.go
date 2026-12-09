// Copyright 2026 Codnect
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

package condition

import (
	"context"
	"errors"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"go.codnect.io/procyon/component"
)

func TestOnGoVersion(t *testing.T) {
	testCases := []struct {
		name    string
		version string

		wantVersion string
		wantPanic   error
	}{
		{
			name:        "normalizes version",
			version:     "1.27",
			wantVersion: "go1.27",
		},
		{
			name:        "preserves normalized version",
			version:     "go1.27",
			wantVersion: "go1.27",
		},
		{
			name:        "normalizes patch version",
			version:     "1.27.1",
			wantVersion: "go1.27.1",
		},
		{
			name:      "panics on empty version",
			version:   "",
			wantPanic: errors.New("invalid Go version: go"),
		},
		{
			name:      "panics on invalid version",
			version:   "invalid",
			wantPanic: errors.New("invalid Go version: goinvalid"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.wantPanic != nil {
				require.PanicsWithValue(t, tc.wantPanic.Error(), func() {
					OnGoVersion(tc.version)
				})
				return
			}

			// when
			condition := OnGoVersion(tc.version)

			// then
			require.NotNil(t, condition)
			assert.Equal(t, tc.wantVersion, condition.version)
			assert.Equal(t, EqualOrNewer, condition.versionRange)
		})
	}
}

func TestGoVersion_Range(t *testing.T) {
	testCases := []struct {
		name         string
		versionRange VersionRange
	}{
		{
			name:         "sets equal or newer range",
			versionRange: EqualOrNewer,
		},
		{
			name:         "sets older than range",
			versionRange: OlderThan,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			condition := OnGoVersion("1.27")

			// when
			result := condition.Range(tc.versionRange)

			// then
			assert.Same(t, condition, result)
			assert.Equal(t, tc.versionRange, condition.versionRange)
		})
	}
}

func TestGoVersion_Matches(t *testing.T) {
	current := parseRuntimeGoVersion(runtime.Version())

	testCases := []struct {
		name       string
		condition  *GoVersion
		wantResult bool
	}{
		{
			name:       "matches equal or newer version",
			condition:  OnGoVersion(current),
			wantResult: true,
		},
		{
			name:       "matches equal version",
			condition:  OnGoVersion(current).Range(EqualOrNewer),
			wantResult: true,
		},
		{
			name:       "does not match equal version as older",
			condition:  OnGoVersion(current).Range(OlderThan),
			wantResult: false,
		},
		{
			name: "does not match invalid version",
			condition: &GoVersion{
				version:      "invalid",
				versionRange: EqualOrNewer,
			},
			wantResult: false,
		},
		{
			name: "does not match invalid version range",
			condition: &GoVersion{
				version:      current,
				versionRange: VersionRange(255),
			},
			wantResult: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			ctx := context.Background()
			container := component.NewStandardContainer()

			// when
			result := tc.condition.Matches(ctx, container)

			// then
			assert.Equal(t, tc.wantResult, result)
		})
	}
}

func TestParseRuntimeGoVersion(t *testing.T) {
	testCases := []struct {
		name        string
		raw         string
		wantVersion string
	}{
		{
			name:        "standard release version",
			raw:         "go1.24.0",
			wantVersion: "go1.24.0",
		},
		{
			name:        "release candidate version",
			raw:         "go1.24rc1",
			wantVersion: "go1.24rc1",
		},
		{
			name:        "version with GOEXPERIMENT suffix",
			raw:         "go1.24.0 X:rangefunc",
			wantVersion: "go1.24.0",
		},
		{
			name:        "devel build version",
			raw:         "devel go1.25-abc1234 Tue Jan 1 00:00:00 2025 +0000",
			wantVersion: "go1.25-abc1234",
		},
		{
			name:        "devel patch build version",
			raw:         "devel go1.25.1-abc1234 Tue Jan 1 00:00:00 2025 +0000",
			wantVersion: "go1.25.1-abc1234",
		},
		{
			name:        "custom suffixed version",
			raw:         "go1.24.0-custom",
			wantVersion: "go1.24.0-custom",
		},
		{
			name:        "devel without version token",
			raw:         "devel",
			wantVersion: "",
		},
		{
			name:        "invalid version",
			raw:         "invalid",
			wantVersion: "",
		},
		{
			name:        "empty version",
			raw:         "",
			wantVersion: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// given

			// when
			parsed := parseRuntimeGoVersion(tc.raw)

			// then
			assert.Equal(t, tc.wantVersion, parsed)
		})
	}
}

func TestGoVersion_MatchesVersion(t *testing.T) {
	testCases := []struct {
		name           string
		runtimeVersion string
		condition      *GoVersion
		wantResult     bool
	}{
		{
			name:           "matches GOEXPERIMENT version equal or newer",
			runtimeVersion: "go1.24.0 X:rangefunc",
			condition:      OnGoVersion("1.24"),
			wantResult:     true,
		},
		{
			name:           "does not match GOEXPERIMENT version as older",
			runtimeVersion: "go1.24.0 X:rangefunc",
			condition:      OnGoVersion("1.24").Range(OlderThan),
			wantResult:     false,
		},
		{
			name:           "matches devel version equal or newer",
			runtimeVersion: "devel go1.25-abc1234 Tue Jan 1 00:00:00 2025 +0000",
			condition:      OnGoVersion("1.25"),
			wantResult:     true,
		},
		{
			name:           "matches devel version older than newer target",
			runtimeVersion: "devel go1.25-abc1234 Tue Jan 1 00:00:00 2025 +0000",
			condition:      OnGoVersion("1.26").Range(OlderThan),
			wantResult:     true,
		},
		{
			name:           "does not match invalid runtime version",
			runtimeVersion: "invalid",
			condition:      OnGoVersion("1.24"),
			wantResult:     false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// given

			// when
			result := tc.condition.matchesVersion(tc.runtimeVersion)

			// then
			assert.Equal(t, tc.wantResult, result)
		})
	}
}
