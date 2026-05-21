package drive

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
)

// DriveRefreshStore is the subset of the engineering store needed by the Drive refresher.
// Using a local interface avoids an import cycle with the engineering package.
type DriveRefreshStore interface {
	ListStaleDriveDocs(ctx context.Context, limit int) ([]DriveDocBinding, error)
	UpsertDriveDocBinding(ctx context.Context, d *DriveDocBinding) error
	UpdateDocumentMarkdown(ctx context.Context, id uuid.UUID, markdown string, updatedAt time.Time) error
}

// DriveRefresher periodically re-syncs stale Drive doc bindings.
type DriveRefresher struct {
	store         DriveRefreshStore
	clientFactory func(userID string) (*Client, error)
	interval      time.Duration
	mu            sync.Mutex
	running       bool
}

// NewDriveRefresher creates a DriveRefresher with a 5-minute tick interval.
func NewDriveRefresher(store DriveRefreshStore, clientFactory func(userID string) (*Client, error)) *DriveRefresher {
	return &DriveRefresher{
		store:         store,
		clientFactory: clientFactory,
		interval:      5 * time.Minute,
	}
}

// Start runs the refresher loop until ctx is cancelled.
func (r *DriveRefresher) Start(ctx context.Context) {
	r.mu.Lock()
	r.running = true
	r.mu.Unlock()

	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			r.mu.Lock()
			r.running = false
			r.mu.Unlock()
			return
		case <-ticker.C:
			r.tick(ctx)
		}
	}
}

func (r *DriveRefresher) tick(ctx context.Context) {
	rows, err := r.store.ListStaleDriveDocs(ctx, 100)
	if err != nil {
		slog.Warn("drive refresher: list stale", "error", err)
		return
	}

	sem := make(chan struct{}, 10)
	var wg sync.WaitGroup

	for _, row := range rows {
		if row.DriveFileID == "" {
			continue
		}

		wg.Add(1)
		sem <- struct{}{}
		go func(row DriveDocBinding) {
			defer wg.Done()
			defer func() { <-sem }()

			userID := ""
			if row.OwnerEmail != nil {
				userID = *row.OwnerEmail
			}

			client, err := r.clientFactory(userID)
			if err != nil {
				slog.Warn("drive refresher: create client", "documentID", row.DocumentID, "error", err)
				r.recordError(ctx, row, err)
				return
			}

			meta, markdown, err := SyncDocument(ctx, client, row.DriveFileID)
			if err != nil {
				slog.Warn("drive refresher: sync", "documentID", row.DocumentID, "error", err)
				r.recordError(ctx, row, err)
				return
			}

			now := time.Now().UTC()
			updated := row
			updated.LastSyncedAt = &now
			updated.SyncError = nil
			updated.Raw = NewSyncErrorPayload(nil)

			if meta != nil {
				if meta.MimeType != "" {
					updated.DriveMime = &meta.MimeType
				}
				if meta.WebViewLink != "" {
					updated.DriveURL = &meta.WebViewLink
				}
				if meta.EmbedLink != "" {
					updated.EmbedURL = &meta.EmbedLink
				}
				if meta.ThumbnailLink != "" {
					updated.ThumbnailURL = &meta.ThumbnailLink
				}
				if len(meta.Owners) > 0 {
					email := meta.Owners[0].EmailAddress
					updated.OwnerEmail = &email
				}
				if meta.ModifiedTime != nil {
					updated.DriveModified = meta.ModifiedTime
				}
			}

			if err := r.store.UpsertDriveDocBinding(ctx, &updated); err != nil {
				slog.Warn("drive refresher: save binding", "error", err)
				return
			}

			if markdown != "" {
				docID, parseErr := uuid.Parse(row.DocumentID)
				if parseErr == nil {
					if err := r.store.UpdateDocumentMarkdown(ctx, docID, markdown, now); err != nil {
						slog.Warn("drive refresher: update markdown", "error", err)
					}
				}
			}
		}(row)
	}

	wg.Wait()
}

func (r *DriveRefresher) recordError(ctx context.Context, row DriveDocBinding, syncErr error) {
	errPayload := NewSyncErrorPayload(syncErr)
	errStr := syncErr.Error()
	updated := row
	updated.SyncError = &errStr
	updated.Raw = errPayload
	if err := r.store.UpsertDriveDocBinding(ctx, &updated); err != nil {
		slog.Warn("drive refresher: record error", "error", err)
	}
}
