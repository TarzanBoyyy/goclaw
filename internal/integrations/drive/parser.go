package drive

import (
	"net/url"
	"regexp"
)

var driveURLPattern = regexp.MustCompile(`^https://(docs|drive)\.google\.com/`)

// fileIDPatterns extract the file ID from various Google Drive URL forms.
var fileIDPatterns = []*regexp.Regexp{
	regexp.MustCompile(`/document/d/([a-zA-Z0-9_-]+)`),
	regexp.MustCompile(`/spreadsheets/d/([a-zA-Z0-9_-]+)`),
	regexp.MustCompile(`/presentation/d/([a-zA-Z0-9_-]+)`),
	regexp.MustCompile(`/file/d/([a-zA-Z0-9_-]+)`),
}

// ParseDriveURL validates a Google Drive URL and extracts the file ID.
// Only URLs matching ^https://(docs|drive)\.google\.com/ are accepted.
func ParseDriveURL(raw string) (fileID string, err error) {
	if raw == "" {
		return "", ErrInvalidURL
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", ErrInvalidURL
	}
	if parsed.Scheme != "https" {
		return "", ErrInvalidURL
	}
	cleaned := "https://" + parsed.Host + parsed.Path
	if !driveURLPattern.MatchString(cleaned) {
		return "", ErrInvalidURL
	}
	path := parsed.Path
	for _, pat := range fileIDPatterns {
		m := pat.FindStringSubmatch(path)
		if len(m) >= 2 {
			return m[1], nil
		}
	}
	return "", ErrInvalidURL
}
