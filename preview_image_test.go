package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/color"
	"image/jpeg"
	"strings"
	"testing"
)

func buildTestDataURI(t *testing.T, width, height int) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: 240, G: 242, B: 245, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85}); err != nil {
		t.Fatalf("failed to encode test jpeg: %v", err)
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestApplyPreviewImageDataURI(t *testing.T) {
	previewImageCache.Flush()
	dataURI := buildTestDataURI(t, 800, 800)

	var og openGraphResult
	applyPreviewImage(context.Background(), "", dataURI, &og)

	if len(og.HQImageData) == 0 {
		t.Fatal("expected non-empty HQImageData")
	}
	if len(og.ImageData) == 0 {
		t.Fatal("expected non-empty ImageData")
	}
	if og.HQWidth != 600 || og.HQHeight != 600 {
		t.Fatalf("expected HQ thumbnail 600x600, got %dx%d", og.HQWidth, og.HQHeight)
	}

	cacheKey := previewImageCacheKey(dataURI)
	if !strings.HasPrefix(cacheKey, "data:") || len(cacheKey) != 69 {
		t.Fatalf("expected compact sha256 cache key of length 69, got len=%d (%q)", len(cacheKey), cacheKey)
	}
	if _, found := previewImageCache.Get(cacheKey); !found {
		t.Fatalf("expected previewImageCache hit for compact key %q", cacheKey)
	}

	var ogCached openGraphResult
	applyPreviewImage(context.Background(), "", dataURI, &ogCached)
	if !bytes.Equal(ogCached.HQImageData, og.HQImageData) {
		t.Fatal("expected second applyPreviewImage call to return cached HQImageData")
	}
}

func TestApplyPreviewImageInvalidDataURI(t *testing.T) {
	previewImageCache.Flush()
	invalidURI := "data:image/jpeg;base64,!!!invalid!!!"

	var og openGraphResult
	applyPreviewImage(context.Background(), "", invalidURI, &og)

	if len(og.HQImageData) != 0 || len(og.ImageData) != 0 {
		t.Fatal("expected empty image data for invalid data URI")
	}
	if _, found := previewImageCache.Get(previewImageCacheKey(invalidURI)); found {
		t.Fatal("did not expect invalid data URI to be cached")
	}
}

func TestSafePreviewImageLogLabel(t *testing.T) {
	dataURI := "data:image/jpeg;base64,/9j/4AAQSkZJRg=="
	label := safePreviewImageLogLabel(dataURI)
	if !strings.HasPrefix(label, "data-uri(len=") {
		t.Fatalf("expected truncated data-uri label, got %q", label)
	}

	httpURL := "https://cdn.example.com/product.jpg"
	if got := safePreviewImageLogLabel(httpURL); got != httpURL {
		t.Fatalf("expected http url unchanged, got %q", got)
	}
}
