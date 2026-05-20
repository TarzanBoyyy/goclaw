package drive

import (
	"encoding/json"
	"time"
)

type DriveFileOwner struct {
	EmailAddress string `json:"emailAddress,omitempty"`
}

// DriveFile models the subset of Google Drive metadata used by the integration.
// Additional fields are included so callers can preserve useful web links.
//
// The exported shape intentionally stays compact and JSON-friendly.
type DriveFile struct {
	ID           string            `json:"id"`
	Name         string            `json:"name,omitempty"`
	MimeType     string            `json:"mimeType,omitempty"`
	ModifiedTime  *time.Time        `json:"modifiedTime,omitempty"`
	Owners       []DriveFileOwner   `json:"owners,omitempty"`
	ThumbnailLink string            `json:"thumbnailLink,omitempty"`
	ExportLinks   map[string]string `json:"exportLinks,omitempty"`
	WebViewLink   string            `json:"webViewLink,omitempty"`
	EmbedLink     string            `json:"embedLink,omitempty"`
}

// DriveDocBinding maps to the engineering_drive_doc table.
type DriveDocBinding struct {
	ID            string          `json:"id" db:"id"`
	DocumentID    string          `json:"documentId" db:"document_id"`
	DriveFileID   string          `json:"driveFileId" db:"drive_file_id"`
	DriveMime     *string         `json:"driveMime,omitempty" db:"drive_mime"`
	DriveURL      *string         `json:"driveUrl,omitempty" db:"drive_url"`
	EmbedURL      *string         `json:"embedUrl,omitempty" db:"embed_url"`
	ThumbnailURL  *string         `json:"thumbnailUrl,omitempty" db:"thumbnail_url"`
	OwnerEmail    *string         `json:"ownerEmail,omitempty" db:"owner_email"`
	DriveModified *time.Time      `json:"driveModified,omitempty" db:"drive_modified"`
	LastSyncedAt  *time.Time      `json:"lastSyncedAt,omitempty" db:"last_synced_at"`
	SyncError     *string         `json:"syncError,omitempty" db:"sync_error"`
	Raw           json.RawMessage `json:"raw" db:"raw"`
	CreatedAt     time.Time       `json:"createdAt" db:"created_at"`
	UpdatedAt     time.Time       `json:"updatedAt" db:"updated_at"`
}

// PickerTokenResponse is returned to the frontend picker bootstrap flow.
type PickerTokenResponse struct {
	Token        string    `json:"token"`
	ExpiresAt    time.Time `json:"expiresAt"`
	DeveloperKey string    `json:"developerKey"`
}
