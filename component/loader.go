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

package component

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
)

// Loader defines the interface responsible for loading registered components.
// It evaluates runtime conditions and only loads components that match.
type Loader interface {
	// Load evaluates each component's conditions and registers the eligible ones.
	// Returns an error if the loading process fails.
	Load(ctx context.Context) error
}

// ConditionalLoader loads component definitions into a container
// only if their associated runtime conditions are satisfied.
type ConditionalLoader struct {
	container  Container
	components []*Component
	evaluator  *conditionEvaluator
}

// NewConditionalLoader creates a ConditionalLoader with the given container and components.
func NewConditionalLoader(container Container, components []*Component) *ConditionalLoader {
	if container == nil {
		panic("nil container")
	}

	return &ConditionalLoader{
		container:  container,
		components: components,
		evaluator:  newConditionEvaluator(container),
	}
}

// Load registers unconditional definitions first, then evaluates conditional
// components by name. Skipped components are retried while registrations make progress.
// Returns an error if any eligible component fails to register.
func (l *ConditionalLoader) Load(ctx context.Context) error {
	if ctx == nil {
		return errors.New("nil context")
	}

	type candidate struct {
		def        *Definition
		conditions []Condition
	}
	pending := make([]candidate, len(l.components))
	for i, comp := range l.components {
		pending[i] = candidate{comp.Definition(), comp.Conditions()}
	}
	slices.SortStableFunc(pending, func(a, b candidate) int {
		switch {
		case len(a.conditions) == 0 && len(b.conditions) > 0:
			return -1
		case len(a.conditions) > 0 && len(b.conditions) == 0:
			return 1
		}
		return cmp.Compare(a.def.Name(), b.def.Name())
	})

	for len(pending) > 0 {
		skipped := pending[:0]
		for _, comp := range pending {
			def := comp.def
			if !l.evaluator.evaluate(ctx, comp.conditions) {
				skipped = append(skipped, comp)
				log.Debug("skipping component '{}' due to unsatisfied conditions", def.Name())
				continue
			}

			if err := l.container.RegisterDefinition(def); err != nil {
				return fmt.Errorf("load component %q: %w", def.Name(), err)
			}
		}

		if len(skipped) == len(pending) {
			break
		}
		pending = skipped
	}

	return nil
}
