package drive

import "errors"

var (
	ErrAuth       = errors.New("drive: authentication failed")
	ErrQuota      = errors.New("drive: storage quota exceeded")
	ErrNotFound   = errors.New("drive: file not found")
	ErrTransient  = errors.New("drive: transient error")
	ErrInvalidURL = errors.New("drive: invalid Google Drive URL")
)
