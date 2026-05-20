package drive

import (
	"context"
	"encoding/json"
	"time"
)

func SyncDocument(ctx context.Context, client *Client, fileID string) (*DriveFile, string, error) {
	if client == nil {
		return nil, "", ErrTransient
	}
	meta, metaErr := client.GetMetadata(ctx, fileID, "name", "mimeType", "modifiedTime", "owners", "thumbnailLink", "exportLinks", "webViewLink", "embedLink")
	markdown, exportErr := client.ExportAsMarkdown(ctx, fileID)
	if metaErr != nil {
		return &DriveFile{ID: fileID}, "", metaErr
	}
	if exportErr != nil {
		return meta, "", exportErr
	}
	return meta, markdown, nil
}

func NewSyncErrorPayload(err error) json.RawMessage {
	if err == nil {
		return json.RawMessage(`{}`)
	}
	payload, _ := json.Marshal(map[string]any{
		"error": err.Error(),
		"at":    time.Now().UTC(),
	})
	return payload
}
