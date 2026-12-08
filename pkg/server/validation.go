package server

import (
  "errors"
  "regexp"
  "strings"
)

const (
  maxNameLength   = 64
  maxContentBytes = 64 * 1024
  // maxBodyBytes leaves room for JSON escaping on top of maxContentBytes.
  maxBodyBytes = 2 * maxContentBytes
)

// Allowlist rather than blocklist: anything outside it, such as "/" or
// control characters, is rejected without having to enumerate it.
var validName = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// validateMessage checks a publish request before it reaches the broker.
// The topic name is used as a map key and listed by GET /topics, so it must
// be short and free of path or control characters.
func validateMessage(m sendMessageRequest) error {
  if len(m.Name) == 0 || len(m.Name) > maxNameLength {
    return errors.New("name must be between 1 and 64 characters")
  }

  if !validName.MatchString(m.Name) || strings.Contains(m.Name, "..") {
    return errors.New("name may only contain letters, digits, '.', '_' and '-', and not '..'")
  }

  if len(m.Content) == 0 || len(m.Content) > maxContentBytes {
    return errors.New("content must be between 1 byte and 64 KB")
  }

  return nil
}
