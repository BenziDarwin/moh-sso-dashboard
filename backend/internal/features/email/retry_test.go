package email

import (
	"context"
	"errors"
	"testing"

	repository "github.com/moh-sso-dashboard/internal/repository/email"
)

type retryEmailRepository struct {
	repository.EmailRepository
	statuses map[string]string
	enqueued int
}

func (r *retryEmailRepository) RequeueFailed(_ context.Context, id string) (bool, error) {
	if r.statuses[id] != "FAILED" {
		return false, nil
	}
	r.statuses[id] = "PENDING"
	return true, nil
}

func (r *retryEmailRepository) GetByID(_ context.Context, id string) (*repository.OutboxMessage, error) {
	status, ok := r.statuses[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return &repository.OutboxMessage{ID: id, Status: status}, nil
}

// Retry requeues a failed email in place and refuses any other status, so it
// never creates a second copy of an email.
func TestRetryRequeuesOnlyFailedEmailsInPlace(t *testing.T) {
	repo := &retryEmailRepository{statuses: map[string]string{"failed": "FAILED", "sent": "SENT", "queued": "PENDING"}}
	service := NewService(nil, repo)
	ctx := context.Background()

	if err := service.Retry(ctx, " failed "); err != nil {
		t.Fatalf("retrying a failed email: %v", err)
	}
	if repo.statuses["failed"] != "PENDING" {
		t.Fatalf("failed email status = %s, want PENDING", repo.statuses["failed"])
	}
	for _, id := range []string{"sent", "queued", "failed"} {
		if err := service.Retry(ctx, id); !errors.Is(err, ErrEmailNotRetryable) {
			t.Fatalf("retrying %s: %v, want ErrEmailNotRetryable", id, err)
		}
	}
	if err := service.Retry(ctx, "missing"); !errors.Is(err, ErrEmailNotFound) {
		t.Fatalf("retrying a missing email: %v, want ErrEmailNotFound", err)
	}
}
