package handler

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"

	"github.com/aimmetal-tech/1ztrip/server/internal/model"
	"github.com/cloudwego/eino/schema"
)

func multipartImageParts(files []*multipart.FileHeader) ([]schema.MessageInputPart, error) {
	parts := make([]schema.MessageInputPart, 0, len(files))
	for i, fileHeader := range files {
		part, err := multipartImagePart(fileHeader)
		if err != nil {
			return nil, fmt.Errorf("images[%d]: %w", i, err)
		}
		parts = append(parts, part)
	}
	return parts, nil
}

func multipartImagePart(fileHeader *multipart.FileHeader) (schema.MessageInputPart, error) {
	file, err := fileHeader.Open()
	if err != nil {
		return schema.MessageInputPart{}, errors.New("could not open uploaded file")
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return schema.MessageInputPart{}, errors.New("could not read uploaded file")
	}
	if len(data) == 0 {
		return schema.MessageInputPart{}, errors.New("uploaded file is empty")
	}

	mimeType := fileHeader.Header.Get("Content-Type")
	if mimeType == "" || mimeType == "application/octet-stream" {
		mimeType = http.DetectContentType(data)
	}
	if !strings.HasPrefix(strings.ToLower(mimeType), "image/") {
		return schema.MessageInputPart{}, fmt.Errorf("content type %q is not an image", mimeType)
	}

	encoded := base64.StdEncoding.EncodeToString(data)
	return schema.MessageInputPart{
		Type: schema.ChatMessagePartTypeImageURL,
		Image: &schema.MessageInputImage{
			MessagePartCommon: schema.MessagePartCommon{
				MIMEType:   mimeType,
				Base64Data: &encoded,
			},
			Detail: schema.ImageURLDetailAuto,
		},
	}, nil
}

func imageInput(part *model.ImageURLPart) *schema.MessageInputImage {
	common := schema.MessagePartCommon{}
	if mimeType, data, ok := parseDataURL(part.URL); ok {
		common.MIMEType = mimeType
		common.Base64Data = &data
	} else {
		common.URL = &part.URL
	}

	return &schema.MessageInputImage{
		MessagePartCommon: common,
		Detail:            imageDetail(part.Detail),
	}
}

func imageDetail(detail string) schema.ImageURLDetail {
	switch detail {
	case "high":
		return schema.ImageURLDetailHigh
	case "low":
		return schema.ImageURLDetailLow
	default:
		return schema.ImageURLDetailAuto
	}
}

func parseDataURL(value string) (string, string, bool) {
	const marker = ";base64,"
	if !strings.HasPrefix(value, "data:") {
		return "", "", false
	}

	body := strings.TrimPrefix(value, "data:")
	index := strings.Index(body, marker)
	if index < 0 {
		return "", "", false
	}

	mimeType := body[:index]
	data := body[index+len(marker):]
	if mimeType == "" || data == "" {
		return "", "", false
	}
	return mimeType, data, true
}
