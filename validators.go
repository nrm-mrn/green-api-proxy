package main

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"
)

var (
	reE164     = regexp.MustCompile(`^\+?[1-9]\d{6,14}$`)
	reFilename = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
)

const MaxMessageLen = 4096

func ValidateCredentials(id, token string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: idInstance is required", ErrInvalidData)
	}
	if strings.TrimSpace(token) == "" {
		return fmt.Errorf("%w: apiTokenInstance is required", ErrInvalidData)
	}
	return nil
}

func ValidatePhone(phone string) error {
	if !reE164.MatchString(strings.TrimSpace(phone)) {
		return fmt.Errorf("%w: phone must be in E.164 format like +1234567890", ErrInvalidData)
	}
	return nil
}

func ValidateMessage(msg string) error {
	if strings.TrimSpace(msg) == "" {
		return fmt.Errorf("%w: message cannot be empty", ErrInvalidData)
	}
	if len(msg) > MaxMessageLen {
		return fmt.Errorf("%w: message exceeds %d characters", ErrInvalidData, MaxMessageLen)
	}
	return nil
}

func ValidateURL(u string) error {
	val := strings.TrimSpace(u)
	parsed, err := url.Parse(val)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return fmt.Errorf("%w: url must be a valid http(s) URL", ErrInvalidData)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("%w: url must be http or https", ErrInvalidData)
	}
	// Disallow spaces and special characters: ~$€%#£?! and percent-encoding (%)
	if strings.ContainsAny(val, " \t~$€%#£?!%") {
		return fmt.Errorf(
			"%w: url must not contain spaces or special characters (~$€%%#£?!) and must not be pre-encoded",
			ErrInvalidData,
		)
	}
	// Must point to a specific file (not a directory), with a non-HTML extension
	base := path.Base(parsed.Path)
	if base == "" || base == "/" || strings.HasSuffix(parsed.Path, "/") {
		return fmt.Errorf("%w: url must point to a specific file", ErrInvalidData)
	}
	if !reFilename.MatchString(base) {
		return fmt.Errorf(
			"%w: filename may only contain letters, digits, dot, dash or underscore",
			ErrInvalidData,
		)
	}
	dot := strings.LastIndexByte(base, '.')
	// If an extension is present and it's html/htm, reject as not a direct file URL
	if dot > 0 && dot < len(base)-1 {
		ext := strings.ToLower(base[dot+1:])
		if ext == "html" || ext == "htm" {
			return fmt.Errorf("%w: url must point to a file (not an HTML page)", ErrInvalidData)
		}
	}
	return nil
}

var _ = errors.Is
