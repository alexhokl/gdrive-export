package helper

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var fileIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// ParseFileID returns the Google Drive file ID of the input, which is either a
// bare file ID or a URL such as
// https://docs.google.com/document/d/<id>/edit,
// https://docs.google.com/spreadsheets/d/<id>/edit#gid=0,
// https://drive.google.com/file/d/<id>/view or
// https://drive.google.com/open?id=<id>.
func ParseFileID(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", fmt.Errorf("file ID or URL cannot be empty")
	}

	if !strings.Contains(input, "://") {
		if !fileIDPattern.MatchString(input) {
			return "", fmt.Errorf("invalid file ID [%s]", input)
		}
		return input, nil
	}

	u, err := url.Parse(input)
	if err != nil {
		return "", fmt.Errorf("invalid URL [%s]: %w", input, err)
	}

	segments := strings.Split(strings.Trim(u.Path, "/"), "/")
	for i := 0; i < len(segments)-1; i++ {
		if segments[i] == "d" && fileIDPattern.MatchString(segments[i+1]) {
			return segments[i+1], nil
		}
	}

	if id := u.Query().Get("id"); fileIDPattern.MatchString(id) {
		return id, nil
	}

	return "", fmt.Errorf("unable to find a file ID in URL [%s]", input)
}

// LooksLikeFileReference reports whether the input is a URL from which a
// Google Drive file ID can be parsed. Bare IDs are not considered, as they
// cannot be told apart from directory names.
func LooksLikeFileReference(input string) bool {
	if !strings.Contains(input, "://") {
		return false
	}
	_, err := ParseFileID(input)
	return err == nil
}
