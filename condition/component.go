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
	"reflect"

	"go.codnect.io/procyon/component"
)

// Component is a condition that matches when a component with the specified
// type or name can be resolved from the container.
type Component struct {
	typ  reflect.Type
	name string
}

// OnComponent creates a condition that matches when a component of the
// specified type can be resolved from the container.
func OnComponent[T any]() *Component {
	return &Component{
		typ: reflect.TypeFor[T](),
	}
}

// OnComponentName creates a condition that matches when a component with the
// specified name can be resolved from the container.
func OnComponentName(name string) *Component {
	return &Component{
		name: name,
	}
}

// Matches reports whether the configured component can be resolved.
func (c *Component) Matches(_ context.Context, container component.Container) bool {
	if container == nil {
		return false
	}

	if c.typ != nil {
		return container.CanResolveType(c.typ)
	}

	if c.name != "" {
		return container.CanResolve(c.name)
	}

	return false
}

// MissingComponent is a condition that matches when a component with the
// specified type or name cannot be resolved from the container.
type MissingComponent struct {
	typ  reflect.Type
	name string
}

// OnMissingComponent creates a condition that matches when a component of the
// specified type cannot be resolved from the container.
func OnMissingComponent[T any]() *MissingComponent {
	return &MissingComponent{
		typ: reflect.TypeFor[T](),
	}
}

// OnMissingComponentName creates a condition that matches when a component
// with the specified name cannot be resolved from the container.
func OnMissingComponentName(name string) *MissingComponent {
	return &MissingComponent{
		name: name,
	}
}

// Matches reports whether the configured component cannot be resolved.
func (m *MissingComponent) Matches(_ context.Context, container component.Container) bool {
	if container == nil {
		return false
	}

	if m.typ != nil {
		return !container.CanResolveType(m.typ)
	}

	if m.name != "" {
		return !container.CanResolve(m.name)
	}

	return false
}
