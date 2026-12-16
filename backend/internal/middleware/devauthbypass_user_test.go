package middleware

import (
	"testing"

	"github.com/google/uuid"
)

// Handlers parse the caller's id as a UUID before writing it to uuid
// columns, so the development bypass user must have one.
func TestDevBypassUserIDIsAUUID(t *testing.T) {
	user := devBypassUser()
	if _, err := uuid.Parse(user.ID); err != nil {
		t.Fatalf("dev bypass user id %q is not a UUID: %v", user.ID, err)
	}
	if user.ID != DevBypassUserID {
		t.Fatalf("dev bypass user id %q, want %q", user.ID, DevBypassUserID)
	}
}
