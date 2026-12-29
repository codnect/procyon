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

package component_test

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	"go.codnect.io/procyon/component"
	"go.codnect.io/procyon/condition"
)

func TestConditionalLoaderOrder(t *testing.T) {
	type service struct{}
	newService := func(name string, conditions ...component.Condition) *component.Component {
		t.Helper()
		def, err := component.MakeDefinition(func() service { return service{} }, component.WithName(name))
		require.NoError(t, err)
		return component.Create(def, conditions...)
	}

	tests := []struct {
		name       string
		components []*component.Component
		want       []string
	}{
		{
			name: "unconditional service takes precedence over fallback",
			components: []*component.Component{
				newService("fallback", condition.OnMissingComponent[service]()),
				newService("user"),
			},
			want: []string{"user"},
		},
		{
			name: "competing fallbacks are evaluated by name",
			components: []*component.Component{
				newService("alpha", condition.OnMissingComponent[service]()),
				newService("beta", condition.OnMissingComponent[service]()),
			},
			want: []string{"alpha"},
		},
		{
			name: "retry skipped conditions while registrations make progress",
			components: []*component.Component{
				newService("a", condition.OnComponentName("b")),
				newService("b", condition.OnComponentName("c")),
				newService("c", condition.OnMissingComponentName("disabled")),
				newService("unreachable", condition.OnComponentName("absent")),
			},
			want: []string{"a", "b", "c"},
		},
	}

	for _, tc := range tests {
		for _, order := range []string{"forward", "reverse"} {
			t.Run(tc.name+"/"+order, func(t *testing.T) {
				components := slices.Clone(tc.components)
				if order == "reverse" {
					slices.Reverse(components)
				}
				original := slices.Clone(components)
				container := component.NewStandardContainer()

				err := component.NewConditionalLoader(container, components).Load(context.Background())

				require.NoError(t, err)
				require.ElementsMatch(t, tc.want, container.DefinitionNames())
				require.True(t, slices.Equal(original, components), "loader changed the caller's slice")
			})
		}
	}
}
