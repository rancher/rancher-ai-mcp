package converter

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

func TestGVRForKind(t *testing.T) {
	tests := map[string]struct {
		kind          string
		expected      schema.GroupVersionResource
		expectedError string
	}{
		"known kind": {
			kind:     "deployment",
			expected: schema.GroupVersionResource{Group: "apps", Version: "v1", Resource: "deployments"},
		},
		"known kind, any case": {
			kind:     "Deployment",
			expected: schema.GroupVersionResource{Group: "apps", Version: "v1", Resource: "deployments"},
		},
		"unknown kind": {
			kind:          "Widget",
			expectedError: `unsupported kind "Widget"`,
		},
		"empty kind": {
			expectedError: `unsupported kind ""`,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			gvr, err := GVRForKind(tt.kind)

			if tt.expectedError != "" {
				require.ErrorContains(t, err, tt.expectedError)
				assert.Empty(t, gvr)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.expected, gvr)
		})
	}
}
