package litellm

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewReturnsProvider(t *testing.T) {
	t.Parallel()
	provider, err := New(WithAPIKey("test-key"))
	require.NoError(t, err)
	require.NotNil(t, provider)
	require.Equal(t, Name, provider.Name())
}

func TestNewWithCustomBaseURL(t *testing.T) {
	t.Parallel()
	provider, err := New(
		WithAPIKey("test-key"),
		WithBaseURL("http://my-proxy:8080/v1"),
	)
	require.NoError(t, err)
	require.NotNil(t, provider)
	require.Equal(t, Name, provider.Name())
}

func TestNewWithCustomName(t *testing.T) {
	t.Parallel()
	provider, err := New(
		WithAPIKey("test-key"),
		WithName("my-litellm"),
	)
	require.NoError(t, err)
	require.NotNil(t, provider)
	require.Equal(t, "my-litellm", provider.Name())
}

func TestDefaultURL(t *testing.T) {
	t.Parallel()
	require.Equal(t, "http://localhost:4000/v1", DefaultURL)
}

func TestProviderName(t *testing.T) {
	t.Parallel()
	require.Equal(t, "litellm", Name)
}
