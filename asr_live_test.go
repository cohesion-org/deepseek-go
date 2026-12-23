//go:build integration

package deepseek_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"math"
	"testing"

	"github.com/cohesion-org/deepseek-go"
	"github.com/cohesion-org/deepseek-go/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sineWAV returns a 440 Hz tone as 16 kHz mono 16-bit PCM WAV.
func sineWAV(t *testing.T, seconds int) []byte {
	t.Helper()
	const sampleRate = 16000
	samples := make([]int16, sampleRate*seconds)
	for i := range samples {
		samples[i] = int16(8000 * math.Sin(2*math.Pi*440*float64(i)/sampleRate))
	}
	dataSize := uint32(2 * len(samples))

	var buf bytes.Buffer
	for _, v := range []any{
		[]byte("RIFF"), 36 + dataSize, []byte("WAVE"),
		[]byte("fmt "), uint32(16), uint16(1), uint16(1), uint32(sampleRate), uint32(2 * sampleRate), uint16(2), uint16(16),
		[]byte("data"), dataSize, samples,
	} {
		require.NoError(t, binary.Write(&buf, binary.LittleEndian, v))
	}
	return buf.Bytes()
}

func TestIntegrationTranscribe(t *testing.T) {
	testutil.SkipUnlessLiveAPI(t)
	config := testutil.LoadTestConfig(t)
	client := deepseek.NewClient(config.APIKey)

	ctx, cancel := context.WithTimeout(context.Background(), config.TestTimeout)
	defer cancel()

	resp, err := client.Transcribe(ctx, &deepseek.TranscriptionRequest{
		File:     bytes.NewReader(sineWAV(t, 1)),
		FileName: "tone.wav",
	})
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.InDelta(t, 1000, resp.DurationMs, 100)
	t.Logf("request_id_set=%t text=%q duration_ms=%d", resp.RequestID != "", resp.Text, resp.DurationMs)
}
