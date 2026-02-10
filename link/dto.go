package link

import (
	"errors"
	"regexp"
)

type AddLinkRequest struct {
	Name    string
	Slug    string
	Address string
}

var (
	nameRegex    = regexp.MustCompile(`^[0-9A-Za-z-_\s\/]{1,200}$`)
	slugRegex    = regexp.MustCompile(`^[0-9A-Za-z-_]{1,200}$`)
	addressRegex = regexp.MustCompile(`^https?://\S+$`)
)

var (
	ErrInvalidName    = errors.New("invalid name provided")
	ErrInvalidSlug    = errors.New("invalid slug provided")
	ErrInvalidAddress = errors.New("invalid address provided")
)

func (r *AddLinkRequest) Validate() error {
	if !nameRegex.MatchString(r.Name) {
		return ErrInvalidName
	}
	if !slugRegex.MatchString(r.Slug) {
		return ErrInvalidSlug
	}
	if !addressRegex.MatchString(r.Address) {
		return ErrInvalidAddress
	}
	return nil
}
