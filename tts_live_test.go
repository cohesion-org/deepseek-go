//go:build integration

package deepseek_test

import (
	"context"
	"io"
	"testing"

	"github.com/cohesion-org/deepseek-go"
	"github.com/cohesion-org/deepseek-go/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegrationCreateSpeech(t *testing.T) {
	testutil.SkipUnlessLiveAPI(t)
	config := testutil.LoadTestConfig(t)
	client := deepseek.NewClient(config.APIKey)

	ctx, cancel := context.WithTimeout(context.Background(), config.TestTimeout)
	defer cancel()

	stream, err := client.CreateSpeech(ctx, &deepseek.SpeechRequest{
		Text:   "Hello from deepseek-go.",
		Format: deepseek.SpeechFormatWAV,
	})
	require.NoError(t, err)
	defer func() { assert.NoError(t, stream.Close()) }()

	audio, err := io.ReadAll(stream)
	require.NoError(t, err)
	t.Logf("received %d bytes, header % x", len(audio), audio[:min(len(audio), 44)])
	require.Greater(t, len(audio), 44)
	assert.Equal(t, "RIFF", string(audio[:4]))
}
