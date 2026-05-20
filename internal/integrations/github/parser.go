package github

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

var prURLPattern = regexp.MustCompile(`^https://github\.com/[\w.-]+/[\w.-]+/pull/\d+$`)

func ParsePRURL(raw string) (owner, repo string, number int, err error) {
	if raw == "" {
		return "", "", 0, ErrInvalidURL
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", "", 0, ErrInvalidURL
	}
	parsed.RawQuery = ""
	parsed.Fragment = ""
	cleaned := strings.TrimRight(parsed.String(), "/")
	if !prURLPattern.MatchString(cleaned) {
		return "", "", 0, ErrInvalidURL
	}
	parts := strings.Split(cleaned, "/")
	if len(parts) < 7 || parsed.Hostname() != "github.com" {
		return "", "", 0, ErrInvalidURL
	}
	number, err = strconv.Atoi(parts[len(parts)-1])
	if err != nil || number <= 0 {
		return "", "", 0, ErrInvalidURL
	}
	return parts[3], parts[4], number, nil
}

func validateURLString(raw string) error {
	if raw == "" {
		return ErrInvalidURL
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() != "github.com" {
		return fmt.Errorf("%w", ErrInvalidURL)
	}
	return nil
}
