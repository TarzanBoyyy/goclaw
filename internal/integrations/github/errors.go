package github

import "errors"

var (
	ErrPRNotFound  = errors.New("github: pull request not found")
	ErrRateLimited = errors.New("github: rate limited")
	ErrAuth        = errors.New("github: authentication failed")
	ErrTransient   = errors.New("github: transient error")
	ErrInvalidURL  = errors.New("github: invalid pull request url")
)
