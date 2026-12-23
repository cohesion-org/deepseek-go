//go:build integration

package deepseek_test

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"testing"

	"github.com/cohesion-org/deepseek-go"
	"github.com/cohesion-org/deepseek-go/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegrationOCR(t *testing.T) {
	testutil.SkipUnlessLiveAPI(t)
	config := testutil.LoadTestConfig(t)
	client := deepseek.NewClient(config.APIKey)

	ctx, cancel := context.WithTimeout(context.Background(), config.TestTimeout)
	defer cancel()

	img := image.NewRGBA(image.Rect(0, 0, 200, 80))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	// Block letters "HI". An image without text can make the model repeat itself up to the output limit.
	for _, stroke := range []image.Rectangle{
		image.Rect(60, 15, 68, 65), image.Rect(68, 36, 90, 44), image.Rect(90, 15, 98, 65),
		image.Rect(120, 15, 128, 65),
	} {
		draw.Draw(img, stroke, image.NewUniform(color.Black), image.Point{}, draw.Src)
	}
	var file bytes.Buffer
	require.NoError(t, png.Encode(&file, img))

	resp, err := client.OCR(ctx, &deepseek.OCRRequest{
		File:     &file,
		FileName: "hi.png",
		Purpose:  deepseek.OCRPurposeTextRecognition,
	})
	require.NoError(t, err)
	require.NotNil(t, resp)
	assert.GreaterOrEqual(t, resp.PageCount, 1)
	require.NotEmpty(t, resp.Pages)
	t.Logf("text=%q finish_reason=%q", resp.Pages[0].Text, resp.Pages[0].FinishReason)
	t.Logf("object=%q page_count=%d pages=%d usage=%+v", resp.Object, resp.PageCount, len(resp.Pages), resp.Usage)
}
