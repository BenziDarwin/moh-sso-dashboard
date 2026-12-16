package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeS3 accepts PutObject requests and keeps the uploaded bodies.
type fakeS3 struct {
	mu      sync.Mutex
	objects map[string][]byte
}

func (f *fakeS3) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "unexpected method", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	f.mu.Lock()
	f.objects[r.URL.Path] = body
	f.mu.Unlock()
	w.Header().Set("ETag", `"etag"`)
	w.WriteHeader(http.StatusOK)
}

func TestS3UploadAcceptsANonSeekableBodyOverPlainHTTP(t *testing.T) {
	fake := &fakeS3{objects: map[string][]byte{}}
	server := httptest.NewServer(fake)
	defer server.Close()

	st, err := NewS3Storage(S3Config{
		Region:          "us-east-1",
		Bucket:          "documents",
		AccessKeyID:     "test",
		SecretAccessKey: "test",
		Endpoint:        server.URL,
		UsePathStyle:    true,
	})
	if err != nil {
		t.Fatal(err)
	}

	content := strings.Repeat("facility,quantity\n", 100)
	hasher := sha256.New()
	// The document upload handler hashes the file while uploading it.
	body := io.TeeReader(strings.NewReader(content), hasher)

	if err := st.Upload(context.Background(), "imports/file.csv", body, int64(len(content)), "text/csv"); err != nil {
		t.Fatalf("upload: %v", err)
	}

	got := fake.objects["/documents/imports/file.csv"]
	if !bytes.Equal(got, []byte(content)) {
		t.Fatalf("stored %d bytes, want %d", len(got), len(content))
	}
	want := sha256.Sum256([]byte(content))
	if !bytes.Equal(hasher.Sum(nil), want[:]) {
		t.Fatal("the caller's hash no longer covers the whole file")
	}
}
