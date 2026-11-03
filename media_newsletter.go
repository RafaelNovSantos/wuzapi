package main

import (
	"context"
	"fmt"
	"io"

	"go.mau.fi/whatsmeow"
)

// newsletterUploader is the subset of *whatsmeow.Client used to upload
// unencrypted media to newsletter (channel) servers.
type newsletterUploader interface {
	UploadNewsletter(context.Context, []byte, whatsmeow.MediaType) (whatsmeow.UploadResponse, error)
}

// uploadNewsletterMedia uploads a temp-file-backed media file to a newsletter.
// Newsletter media is sent unencrypted and returns a Handle that must be passed
// as SendRequestExtra.MediaHandle. The payload size has already been bounded by
// readOutgoingMedia, and the media store limiter caps concurrent buffers.
func uploadNewsletterMedia(parent context.Context, client newsletterUploader, media *mediaFile, kind whatsmeow.MediaType) (whatsmeow.UploadResponse, error) {
	if client == nil {
		return whatsmeow.UploadResponse{}, fmt.Errorf("whatsmeow client is nil")
	}
	ctx, cancel, err := mediaContext(parent)
	if err != nil {
		return whatsmeow.UploadResponse{}, err
	}
	defer cancel()
	store, _ := getMediaStore()
	release, err := store.acquire(ctx)
	if err != nil {
		return whatsmeow.UploadResponse{}, err
	}
	defer release()
	f, err := media.Open()
	if err != nil {
		return whatsmeow.UploadResponse{}, err
	}
	defer f.Close()
	data, err := io.ReadAll(contextReader{ctx, f})
	if err != nil {
		return whatsmeow.UploadResponse{}, err
	}
	return client.UploadNewsletter(ctx, data, kind)
}

