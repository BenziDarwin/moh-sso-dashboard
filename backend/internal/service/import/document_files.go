package service

import (
	"context"
	"fmt"
	"io"

	"github.com/google/uuid"

	db "github.com/moh-sso-dashboard/internal/db/sqlc"
	"github.com/moh-sso-dashboard/internal/storage"
)

// DocumentFiles opens an uploaded document's file.
type DocumentFiles interface {
	Open(ctx context.Context, doc db.Document) (io.ReadCloser, error)
}

// StorageLocationLookup returns the storage provider of a storage location.
type StorageLocationLookup func(ctx context.Context, id uuid.UUID) (provider string, err error)

// StorageProviders returns the storage for a provider name.
type StorageProviders interface {
	Get(provider string) (storage.Storage, error)
}

// NewDocumentFiles reads each document from the storage location it was
// uploaded to, as the upload handler wrote it there. A document without a
// storage location, or a service without a lookup, uses fallback, the
// storage selected by STORAGE_PROVIDER.
func NewDocumentFiles(lookup StorageLocationLookup, providers StorageProviders, fallback storage.Storage) DocumentFiles {
	return &locationDocumentFiles{lookup: lookup, providers: providers, fallback: fallback}
}

type locationDocumentFiles struct {
	lookup    StorageLocationLookup
	providers StorageProviders
	fallback  storage.Storage
}

func (f *locationDocumentFiles) Open(ctx context.Context, doc db.Document) (io.ReadCloser, error) {
	store, err := f.storageFor(ctx, doc)
	if err != nil {
		return nil, err
	}
	return store.Download(ctx, doc.ObjectKey)
}

func (f *locationDocumentFiles) storageFor(ctx context.Context, doc db.Document) (storage.Storage, error) {
	if doc.StorageLocationID == uuid.Nil || f.lookup == nil || f.providers == nil {
		if f.fallback == nil {
			return nil, fmt.Errorf("no storage configured for document %s", doc.ID)
		}
		return f.fallback, nil
	}
	provider, err := f.lookup(ctx, doc.StorageLocationID)
	if err != nil {
		return nil, fmt.Errorf("look up storage location %s: %w", doc.StorageLocationID, err)
	}
	store, err := f.providers.Get(provider)
	if err != nil {
		return nil, fmt.Errorf("storage for location %s (%s): %w", doc.StorageLocationID, provider, err)
	}
	return store, nil
}
