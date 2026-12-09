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
)

var _ Resource = (*FileResource)(nil)

// FileResource represents a resource on the local filesystem.
type FileResource struct {
	path string
}

// NewFileResource creates a new FileResource for the given path.
func NewFileResource(path string) *FileResource {
	return &FileResource{
		path: path,
	}
}

// Name returns the base name of the file resource.
func (r *FileResource) Name() string {
	if r.path == "" {
		return ""
	}

	return filepath.Base(filepath.Clean(r.path))
}

// Location returns the original path of the file resource.
func (r *FileResource) Location() string {
	return r.path
}

// Exists reports whether the file resource exists and can be statted.
func (r *FileResource) Exists() bool {
	_, err := os.Stat(r.path)
	return err == nil
}

// Reader opens the file resource for reading.
// The caller is responsible for closing the returned reader.
func (r *FileResource) Reader() (io.ReadCloser, error) {
	return r.File()
}

// File opens the file resource and returns an fs.File.
// The caller is responsible for closing the returned file.
func (r *FileResource) File() (fs.File, error) {
	file, err := os.Open(r.path)
	if err != nil {
		return nil, err
	}

	return file, nil
}
