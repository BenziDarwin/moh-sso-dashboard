package service

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"

	db "github.com/moh-sso-dashboard/internal/db/sqlc"
	"github.com/moh-sso-dashboard/internal/storage"
)

type namedStorage struct {
	storage.Storage
	name string
}

func (s namedStorage) Download(_ context.Context, objectKey string) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader(s.name + ":" + objectKey)), nil
}

type providerMap map[string]storage.Storage

func (m providerMap) Get(provider string) (storage.Storage, error) {
	s, ok := m[provider]
	if !ok {
		return nil, errors.New("unsupported storage provider")
	}
	return s, nil
}

func readAll(t *testing.T, files DocumentFiles, doc db.Document) (string, error) {
	t.Helper()
	r, err := files.Open(context.Background(), doc)
	if err != nil {
		return "", err
	}
	defer r.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(b), nil
}

func TestDocumentFilesReadFromTheDocumentsStorageLocation(t *testing.T) {
	localLocation := uuid.New()
	minioLocation := uuid.New()
	lookup := func(_ context.Context, id uuid.UUID) (string, error) {
		switch id {
		case localLocation:
			return "local", nil
		case minioLocation:
			return "minio", nil
		}
		return "", errors.New("storage location not found")
	}
	files := NewDocumentFiles(lookup, providerMap{
		"local": namedStorage{name: "local"},
		"minio": namedStorage{name: "minio"},
	}, namedStorage{name: "default"})

	cases := []struct {
		name     string
		location uuid.UUID
		want     string
	}{
		{"local location while STORAGE_PROVIDER is another", localLocation, "local:key"},
		{"minio location", minioLocation, "minio:key"},
		{"no location uses STORAGE_PROVIDER", uuid.Nil, "default:key"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := readAll(t, files, db.Document{ID: uuid.New(), ObjectKey: "key", StorageLocationID: tc.location})
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("read %q, want %q", got, tc.want)
			}
		})
	}

	if _, err := readAll(t, files, db.Document{ID: uuid.New(), ObjectKey: "key", StorageLocationID: uuid.New()}); err == nil {
		t.Fatal("an unknown storage location must fail, not fall back to STORAGE_PROVIDER")
	}
}

func TestDocumentFilesWithoutLookupUseTheDefaultStorage(t *testing.T) {
	files := NewDocumentFiles(nil, nil, namedStorage{name: "default"})
	got, err := readAll(t, files, db.Document{ID: uuid.New(), ObjectKey: "key", StorageLocationID: uuid.New()})
	if err != nil || got != "default:key" {
		t.Fatalf("got %q, %v", got, err)
	}
}
