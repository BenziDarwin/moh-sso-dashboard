package service

import (
	"context"
	"errors"
	"fmt"

	logger "github.com/moh-sso-dashboard/internal/log"
	"github.com/moh-sso-dashboard/internal/model"
	repository "github.com/moh-sso-dashboard/internal/repository/email"
	"github.com/moh-sso-dashboard/internal/utils"
)

type QueueService struct {
	repo   repository.EmailRepository
	logger *logger.Logger
}

func NewQueueService(
	repo repository.EmailRepository,
	logger *logger.Logger,
) (*QueueService, error) {
	if repo == nil {
		return nil, errors.New("email repository is required")
	}

	if logger == nil {
		return nil, errors.New("logger is required")
	}

	return &QueueService{
		repo:   repo,
		logger: logger,
	}, nil
}

func (q *QueueService) Enqueue(ctx context.Context, msg model.Message) (enqueueErr error) {
	logSubject := msg.Subject
	safeLogError := func(err error) error { return err }
	if msg.Metadata["application_id"] != "" {
		logSubject = "[platform notification]"
		safeLogError = func(error) error { return errors.New("platform email queue operation failed") }
		defer func() {
			if enqueueErr != nil {
				enqueueErr = errors.New("platform email queue operation failed")
			}
		}()
	}
	if q == nil {
		return errors.New("queue service is nil")
	}

	if err := utils.ValidateMessage(msg); err != nil {
		q.logger.Error(
			"email message validation failed",
			"error", safeLogError(err),
			"subject", logSubject,
		)

		return fmt.Errorf("validate email message: %w", err)
	}

	queued, err := q.repo.Enqueue(ctx, msg)
	if err != nil {
		q.logger.Error(
			"failed to enqueue email message",
			"error", safeLogError(err),
			"subject", logSubject,
		)

		return fmt.Errorf("enqueue email message: %w", err)
	}

	q.logger.Info(
		"email message queued successfully",
		"email_id", queued.ID,
		"subject", logSubject,
	)

	return nil
}
