package worker

import (
	"context"
	"database/sql"
	"errors"
	"time"

	logger "github.com/moh-sso-dashboard/internal/log"
	"github.com/moh-sso-dashboard/internal/model"
	repository "github.com/moh-sso-dashboard/internal/repository/email"
	"github.com/mohuganda/moh-sso-dashboard/backend/core"
)

type EmailSender interface {
	Send(ctx context.Context, msg model.Message) error
}

type EmailWorker struct {
	status    *core.WorkerStatus
	heartbeat func(context.Context)
	repo      repository.EmailRepository
	sender    EmailSender
	pollEvery time.Duration
	batchSize int32
	logger    *logger.Logger
	// lastStuckReset is when emails stuck in PROCESSING were last released.
	lastStuckReset time.Time
	// sentRetention is how long SENT emails are kept; 0 keeps them forever.
	sentRetention time.Duration
	lastPrune     time.Time
}

// pruneInterval is how often sent emails past their retention are deleted.
const pruneInterval = time.Hour

// stuckResetInterval is how often the worker releases emails another worker
// left PROCESSING when it stopped mid-batch.
const stuckResetInterval = time.Minute

func NewEmailWorker(
	repo repository.EmailRepository,
	sender EmailSender,
	pollEvery time.Duration,
	batchSize int32,
	logger *logger.Logger,
) (*EmailWorker, error) {
	if repo == nil {
		return nil, errors.New("email repository is required")
	}

	if sender == nil {
		return nil, errors.New("email sender is required")
	}

	if logger == nil {
		return nil, errors.New("logger is required")
	}

	if pollEvery <= 0 {
		pollEvery = 5 * time.Second
	}

	if batchSize <= 0 {
		batchSize = 20
	}

	return &EmailWorker{
		repo:      repo,
		sender:    sender,
		pollEvery: pollEvery,
		batchSize: batchSize,
		logger:    logger,
	}, nil
}

func (w *EmailWorker) Start(ctx context.Context) error {
	if w == nil {
		return errors.New("email worker is nil")
	}

	defer w.status.Stop()

	w.logger.Info("email worker started")

	ticker := time.NewTicker(w.pollEvery)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("email worker shutting down")
			return nil

		case <-ticker.C:
			w.process(ctx)
		}
	}
}

func (w *EmailWorker) process(ctx context.Context) {
	defer recoverWorkerPanic(w.logger, "email worker")

	select {
	case <-ctx.Done():
		return
	default:
	}

	w.releaseStuck(ctx)
	w.pruneSent(ctx)

	items, err := w.repo.ClaimNextBatch(ctx, w.batchSize)
	if ctx.Err() == nil {
		w.status.RecordPoll(time.Now(), err)
	}
	if err != nil {
		w.logger.Error(
			"email worker failed to claim batch",
			"error", err,
		)
		return
	}

	if w.heartbeat != nil {
		w.heartbeat(ctx)
	}
	if len(items) == 0 {
		return
	}

	w.logger.Info(
		"email worker claimed batch",
		"count", len(items),
	)

	for _, item := range items {
		if w.heartbeat != nil {
			w.heartbeat(ctx)
		}
		itemCtx := platformMessageContext(ctx, item.Message.Metadata)
		logPlatformAttempt(itemCtx, "email_delivery_attempt", item.ID)
		select {
		case <-ctx.Done():
			return
		default:
		}

		if err := w.sender.Send(itemCtx, item.Message); err != nil {
			if item.Message.Metadata["application_id"] != "" {
				err = errors.New("platform email transport failed")
			}
			attempts := item.Attempts + 1

			// Each email carries its own limit (max_attempts, default 5).
			if attempts >= item.MaxAttempts {
				if markErr := w.repo.MarkFailed(ctx, item.ID, attempts, err.Error()); markErr != nil {
					w.logger.Error(
						"email worker failed to mark email as failed",
						"email_id", item.ID,
						"attempts", attempts,
						"error", markErr,
					)
					continue
				}

				w.logger.Error(
					"email permanently failed",
					"email_id", item.ID,
					"attempts", attempts,
					"error", err,
				)

				continue
			}

			delay := retryDelay(attempts)
			if markErr := w.repo.MarkRetry(ctx, item.ID, attempts, err.Error(), delay); markErr != nil {
				w.logger.Error(
					"email worker failed to mark email for retry",
					"email_id", item.ID,
					"attempts", attempts,
					"error", markErr,
				)
				continue
			}

			w.logger.Error(
				"email send failed and scheduled for retry",
				"email_id", item.ID,
				"attempts", attempts,
				"retry_after", delay.String(),
				"error", err,
			)

			continue
		}

		if err := w.repo.MarkSent(ctx, item.ID); err != nil {
			w.logger.Error(
				"email worker failed to mark email as sent",
				"email_id", item.ID,
				"error", err,
			)
			continue
		}

		w.logger.Info(
			"email sent successfully",
			"email_id", item.ID,
		)
	}
}

// releaseStuck returns emails stuck in PROCESSING (their worker stopped
// mid-send) to the queue, at most once per stuckResetInterval.
func (w *EmailWorker) releaseStuck(ctx context.Context) {
	now := time.Now()
	if !w.lastStuckReset.IsZero() && now.Sub(w.lastStuckReset) < stuckResetInterval {
		return
	}
	w.lastStuckReset = now

	released, err := w.repo.ResetStuckJobs(ctx)
	if err != nil {
		w.logger.Error("email worker failed to release stuck emails", "error", err)
		return
	}
	if released > 0 {
		w.logger.Warn("email worker released emails stuck in processing", "count", released)
	}
}

// SetSentRetention makes the worker delete SENT emails this long after they
// were sent. Zero or less keeps them forever.
func (w *EmailWorker) SetSentRetention(retention time.Duration) { w.sentRetention = retention }

// pruneSent deletes SENT emails older than the retention, at most once per
// pruneInterval.
func (w *EmailWorker) pruneSent(ctx context.Context) {
	if w.sentRetention <= 0 {
		return
	}
	now := time.Now()
	if !w.lastPrune.IsZero() && now.Sub(w.lastPrune) < pruneInterval {
		return
	}
	w.lastPrune = now

	deleted, err := w.repo.DeleteSentOlderThan(ctx, sql.NullTime{Time: now.Add(-w.sentRetention), Valid: true})
	if err != nil {
		w.logger.Error("email worker failed to delete old sent emails", "error", err)
		return
	}
	if deleted > 0 {
		w.logger.Info("email worker deleted old sent emails", "count", deleted)
	}
}

func (w *EmailWorker) SetHeartbeat(callback func(context.Context)) { w.heartbeat = callback }

func (w *EmailWorker) SetStatus(status *core.WorkerStatus) { w.status = status }
