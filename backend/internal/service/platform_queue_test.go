package service

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	logger "github.com/moh-sso-dashboard/internal/log"
	"github.com/moh-sso-dashboard/internal/model"
	repository "github.com/moh-sso-dashboard/internal/repository/email"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

type platformQueueRepository struct {
	repository.EmailRepository
	err   error
	calls int
}

func (r *platformQueueRepository) Enqueue(context.Context, model.Message) (*repository.OutboxMessage, error) {
	r.calls++
	if r.err != nil {
		return nil, r.err
	}
	return &repository.OutboxMessage{ID: "queue-id"}, nil
}

func TestPlatformQueueDiagnosticsRedactContent(t *testing.T) {
	for _, outcome := range []string{"success", "repository failure", "validation failure"} {
		t.Run(outcome, func(t *testing.T) {
			var output bytes.Buffer
			previous := log.Logger
			log.Logger = zerolog.New(&output)
			defer func() { log.Logger = previous }()
			repo := &platformQueueRepository{}
			msg := model.Message{Subject: "private-patient-subject", TextBody: "private-message-body", To: []model.Address{{Email: "private-recipient@example.org"}}, Metadata: map[string]string{"application_id": "pilot"}}
			if outcome == "repository failure" {
				repo.err = errors.New("provider includes private-recipient@example.org and private-message-body")
			}
			if outcome == "validation failure" {
				msg.To = nil
			}
			queue, err := NewQueueService(repo, logger.NewLogger())
			if err != nil {
				t.Fatal(err)
			}
			err = queue.Enqueue(context.Background(), msg)
			if outcome == "success" && err != nil {
				t.Fatal(err)
			}
			if outcome != "success" && (err == nil || err.Error() != "platform email queue operation failed") {
				t.Fatalf("unsafe error: %v", err)
			}
			for _, private := range []string{msg.Subject, msg.TextBody, "private-recipient@example.org"} {
				if strings.Contains(output.String(), private) {
					t.Fatalf("private content leaked into %s diagnostics", outcome)
				}
			}
			if !strings.Contains(output.String(), "[platform notification]") {
				t.Fatal("missing redacted queue diagnostics")
			}
			wantCalls := 1
			if outcome == "validation failure" {
				wantCalls = 0
			}
			if repo.calls != wantCalls {
				t.Fatalf("enqueue calls = %d, want %d", repo.calls, wantCalls)
			}
		})
	}
}
