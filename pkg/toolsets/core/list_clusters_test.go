package core

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/rest"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	dynamicfake "k8s.io/client-go/dynamic/fake"

	"github.com/rancher/rancher-ai-mcp/internal/middleware"
	"github.com/rancher/rancher-ai-mcp/pkg/client"
)

func TestListClusters(t *testing.T) {
	fakeToken := "fakeToken"

	scheme := runtime.NewScheme()
	_ = corev1.AddToScheme(scheme)
	_ = metav1.AddMetaToScheme(scheme)

	customListKinds := map[schema.GroupVersionResource]string{
		{Group: "management.cattle.io", Version: "v3", Resource: "clusters"}: "ClusterList",
	}

	t.Run("list multiple clusters", func(t *testing.T) {
		cluster1 := &unstructured.Unstructured{
			Object: map[string]any{
				"apiVersion": "management.cattle.io/v3",
				"kind":       "Cluster",
				"metadata": map[string]any{
					"name": "cluster-1",
				},
			},
		}

		cluster2 := &unstructured.Unstructured{
			Object: map[string]any{
				"apiVersion": "management.cattle.io/v3",
				"kind":       "Cluster",
				"metadata": map[string]any{
					"name": "cluster-2",
				},
			},
		}

		fakeDynClient := dynamicfake.NewSimpleDynamicClientWithCustomListKinds(scheme, customListKinds, cluster1, cluster2)

		c := &client.Client{
			DynClientCreator: func(inConfig *rest.Config) (dynamic.Interface, error) {
				return fakeDynClient, nil
			},
		}
		tools := Tools{client: newFakeToolsClient(c, fakeToken)}

		result, _, err := tools.listClusters(middleware.WithToken(t.Context(), fakeToken), &mcp.CallToolRequest{}, struct{}{})

		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.Len(t, result.Content, 1)

		expectedResult := `{
    "llm": [
        {
            "apiVersion": "management.cattle.io/v3",
            "kind": "Cluster",
            "metadata": {
                "name": "cluster-1"
            }
        },
        {
            "apiVersion": "management.cattle.io/v3",
            "kind": "Cluster",
            "metadata": {
                "name": "cluster-2"
            }
        }
    ],
    "uiContext": [
        {
            "cluster": "local",
            "kind": "Cluster",
            "name": "cluster-1",
            "namespace": "",
            "type": "management.cattle.io.cluster"
        },
        {
            "cluster": "local",
            "kind": "Cluster",
            "name": "cluster-2",
            "namespace": "",
            "type": "management.cattle.io.cluster"
        }
    ]
}`
		text := result.Content[0].(*mcp.TextContent).Text
		assert.JSONEq(t, expectedResult, text)
	})

	t.Run("forbidden with an empty response body", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
			writer.WriteHeader(http.StatusForbidden)
		}))
		defer server.Close()

		rancher, err := client.NewClientWithURL(true, server.URL)
		require.NoError(t, err)

		_, _, err = NewTools(rancher, true).listClusters(t.Context(), &mcp.CallToolRequest{}, struct{}{})
		require.True(t, apierrors.IsForbidden(err))
		assert.ErrorContains(t, err, "list clusters")
	})
}
