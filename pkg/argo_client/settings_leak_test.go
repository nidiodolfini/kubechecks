package argo_client

import (
	"context"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"k8s.io/client-go/kubernetes/fake"

	"github.com/zapier/kubechecks/pkg/config"
)

// Regression (medgrupo.8): the settings manager informers must stop when the caller
// is done, even under a context that never ends (the check's context.Background()).
func TestNewArgoDBStopsInformers(t *testing.T) {
	a := &ArgoClient{k8s: fake.NewClientset(), cfg: config.ServerConfig{ArgoCDNamespace: "argocd"}}
	before := runtime.NumGoroutine()

	_, argoDB, stop := a.newArgoDB(context.Background())
	_, _ = argoDB.ListHelmRepositories(context.Background()) // starts the informers
	require.Greater(t, runtime.NumGoroutine(), before+5, "informers did not start; the test proves nothing")

	stop()
	require.Eventually(t, func() bool { return runtime.NumGoroutine() <= before+2 },
		10*time.Second, 50*time.Millisecond, "informer goroutines still running after stop")
}
