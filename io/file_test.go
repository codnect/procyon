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
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFileResource_Name(t *testing.T) {
	testCases := []struct {
		name     string
		path     string
		wantName string
	}{
		{
			name:     "nested path",
			path:     "anyPath/anyName.anyExt",
			wantName: "anyName.anyExt",
		},
		{
			name:     "bare filename",
			path:     "procyon.yaml",
			wantName: "procyon.yaml",
		},
		{
			name:     "current directory prefix",
			path:     "./procyon.yaml",
			wantName: "procyon.yaml",
		},
		{
			name:     "trailing slash",
			path:     "resources/",
			wantName: "resources",
		},
		{
			name:     "uncleaned dot path",
			path:     "resources/./",
			wantName: "resources",
		},
		{
			name:     "empty path",
			path:     "",
			wantName: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			fileResource := NewFileResource(tc.path)

			// when
			name := fileResource.Name()

			// then
			require.Equal(t, tc.wantName, name)
		})
	}
}

func TestFileResource_Location(t *testing.T) {
	testCases := []struct {
		name         string
		path         string
		wantLocation string
	}{
		{
			name:         "nested path",
			path:         "anyPath/anyName.anyExt",
			wantLocation: "anyPath/anyName.anyExt",
		},
		{
			name:         "bare filename",
			path:         "procyon.yaml",
			wantLocation: "procyon.yaml",
		},
		{
			name:         "empty path",
			path:         "",
			wantLocation: "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			fileResource := NewFileResource(tc.path)

			// when
			location := fileResource.Location()

			// then
			require.Equal(t, tc.wantLocation, location)
		})
	}
}

func TestFileResource_Exists(t *testing.T) {
	rootDir := t.TempDir()
	workDir := filepath.Join(rootDir, "work")
	subDir := filepath.Join(workDir, "resources")

	require.NoError(t, os.MkdirAll(subDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(rootDir, "parent.yaml"), []byte("parent"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(workDir, "procyon.yaml"), []byte("cwd"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(subDir, "procyon.yaml"), []byte("sub"), 0644))

	t.Chdir(workDir)

	testCases := []struct {
		name       string
		path       string
		wantResult bool
	}{
		{
			name:       "file in current directory",
			path:       "procyon.yaml",
			wantResult: true,
		},
		{
			name:       "file with dot-slash prefix",
			path:       "./procyon.yaml",
			wantResult: true,
		},
		{
			name:       "file in subdirectory",
			path:       filepath.Join("resources", "procyon.yaml"),
			wantResult: true,
		},
		{
			name:       "file in parent directory",
			path:       filepath.Join("..", "parent.yaml"),
			wantResult: true,
		},
		{
			name:       "absolute file path",
			path:       filepath.Join(subDir, "procyon.yaml"),
			wantResult: true,
		},
		{
			name:       "missing file in current directory",
			path:       "missing.yaml",
			wantResult: false,
		},
		{
			name:       "missing file in subdirectory",
			path:       filepath.Join("resources", "missing.yaml"),
			wantResult: false,
		},
		{
			name:       "empty path",
			path:       "",
			wantResult: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			fileResource := NewFileResource(tc.path)

			// when
			exists := fileResource.Exists()

			// then
			require.Equal(t, tc.wantResult, exists)
		})
	}
}

func TestFileResource_Reader(t *testing.T) {
	workDir := t.TempDir()
	subDir := filepath.Join(workDir, "resources")

	require.NoError(t, os.MkdirAll(subDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(workDir, "procyon.yaml"), []byte("cwd-content"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(subDir, "procyon.yaml"), []byte("sub-content"), 0644))

	t.Chdir(workDir)

	testCases := []struct {
		name        string
		path        string
		wantErr     bool
		wantErrIs   error
		wantContent string
	}{
		{
			name:        "file in current directory",
			path:        "procyon.yaml",
			wantContent: "cwd-content",
		},
		{
			name:        "file with dot-slash prefix",
			path:        "./procyon.yaml",
			wantContent: "cwd-content",
		},
		{
			name:        "file in subdirectory",
			path:        filepath.Join("resources", "procyon.yaml"),
			wantContent: "sub-content",
		},
		{
			name:      "missing file",
			path:      "missing.yaml",
			wantErr:   true,
			wantErrIs: fs.ErrNotExist,
		},
		{
			name:    "empty path",
			path:    "",
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			fileResource := NewFileResource(tc.path)

			// when
			reader, err := fileResource.Reader()

			// then
			if tc.wantErr {
				require.Nil(t, reader)
				require.Error(t, err)
				if tc.wantErrIs != nil {
					require.ErrorIs(t, err, tc.wantErrIs)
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
			require.Equal(t, tc.wantContent, string(data))
		})
	}
}

func TestFileResource_File(t *testing.T) {
	workDir := t.TempDir()
	subDir := filepath.Join(workDir, "resources")

	require.NoError(t, os.MkdirAll(subDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(workDir, "procyon.yaml"), []byte("cwd-content"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(subDir, "procyon.yaml"), []byte("sub-content"), 0644))

	t.Chdir(workDir)

	testCases := []struct {
		name        string
		path        string
		wantErr     bool
		wantErrIs   error
		wantContent string
	}{
		{
			name:        "file in current directory",
			path:        "procyon.yaml",
			wantContent: "cwd-content",
		},
		{
			name:        "file in subdirectory",
			path:        filepath.Join("resources", "procyon.yaml"),
			wantContent: "sub-content",
		},
		{
			name:      "missing file returns untyped nil",
			path:      filepath.Join("resources", "missing.yaml"),
			wantErr:   true,
			wantErrIs: fs.ErrNotExist,
		},
		{
			name:    "empty path returns untyped nil",
			path:    "",
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// given
			fileResource := NewFileResource(tc.path)

			// when
			file, err := fileResource.File()

			// then
			if tc.wantErr {
				require.Nil(t, file)
				require.Error(t, err)
				if tc.wantErrIs != nil {
					require.ErrorIs(t, err, tc.wantErrIs)
				}
				return
			}

			require.NoError(t, err)
			require.NotNil(t, file)
			defer func() {
				require.NoError(t, file.Close())
			}()

			info, statErr := file.Stat()
			require.NoError(t, statErr)
			require.Equal(t, fileResource.Name(), info.Name())

			data, readErr := io.ReadAll(file)
			require.NoError(t, readErr)
			require.Equal(t, tc.wantContent, string(data))
		})
	}
}
