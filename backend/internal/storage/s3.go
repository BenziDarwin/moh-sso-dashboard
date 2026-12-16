package storage

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awscfg "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3Config struct {
	Region          string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string

	// For MinIO or other S3-compatible storage.
	Endpoint     string // e.g. http://minio:9000 (leave empty for AWS)
	UsePathStyle bool
}

type s3Storage struct {
	bucket       string
	region       string
	endpoint     string
	usePathStyle bool
	client       *s3.Client
}

func NewS3Storage(cfg S3Config) (Storage, error) {
	opts := []func(*awscfg.LoadOptions) error{
		awscfg.WithRegion(defaultRegion(cfg.Region)),
	}

	// Use explicit creds if provided, otherwise fall back to AWS default chain.
	if strings.TrimSpace(cfg.AccessKeyID) != "" && strings.TrimSpace(cfg.SecretAccessKey) != "" {
		opts = append(opts, awscfg.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		))
	}

	// Custom endpoint for MinIO / S3-compatible
	if strings.TrimSpace(cfg.Endpoint) != "" {
		endpoint := strings.TrimRight(strings.TrimSpace(cfg.Endpoint), "/")

		opts = append(opts, awscfg.WithHTTPClient(&http.Client{}))
		opts = append(opts, awscfg.WithEndpointResolverWithOptions(
			aws.EndpointResolverWithOptionsFunc(func(service, region string, _ ...interface{}) (aws.Endpoint, error) {
				if service == s3.ServiceID {
					return aws.Endpoint{
						URL:               endpoint,
						HostnameImmutable: true,
					}, nil
				}
				return aws.Endpoint{}, &aws.EndpointNotFoundError{}
			}),
		))
	}

	awsCfg, err := awscfg.LoadDefaultConfig(context.Background(), opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to init s3 client: %w", err)
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = cfg.UsePathStyle
	})

	return &s3Storage{
		bucket:       strings.TrimSpace(cfg.Bucket),
		region:       defaultRegion(cfg.Region),
		endpoint:     strings.TrimRight(strings.TrimSpace(cfg.Endpoint), "/"),
		usePathStyle: cfg.UsePathStyle,
		client:       client,
	}, nil
}

func (s *s3Storage) Upload(ctx context.Context, objectKey string, r io.Reader, size int64, contentType string) error {
	body, cleanup, err := s.uploadBody(r)
	if err != nil {
		return err
	}
	defer cleanup()
	r = body

	_, err = s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(objectKey),
		Body:          r,
		ContentLength: aws.Int64(size),
		ContentType:   aws.String(defaultContentType(contentType)),
	})
	return err
}

// uploadBody makes the body seekable when the endpoint is plain HTTP. The
// SDK signs the payload's SHA-256 there, which needs a seekable body; over
// HTTPS it streams with a trailing checksum instead. Callers such as the
// document upload hash the file while uploading through an io.TeeReader, so
// a non-seekable body is spooled to a temporary file first.
func (s *s3Storage) uploadBody(r io.Reader) (io.Reader, func(), error) {
	noop := func() {}
	if _, ok := r.(io.ReadSeeker); ok || !strings.HasPrefix(strings.ToLower(s.endpoint), "http://") {
		return r, noop, nil
	}
	tmp, err := os.CreateTemp("", "s3-upload-*")
	if err != nil {
		return nil, noop, fmt.Errorf("spool upload: %w", err)
	}
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
	}
	if _, err := io.Copy(tmp, r); err != nil {
		cleanup()
		return nil, noop, fmt.Errorf("spool upload: %w", err)
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		cleanup()
		return nil, noop, fmt.Errorf("spool upload: %w", err)
	}
	return tmp, cleanup, nil
}

func (s *s3Storage) Download(ctx context.Context, objectKey string) (io.ReadCloser, error) {
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(objectKey),
	})
	if err != nil {
		return nil, err
	}

	return out.Body, nil
}

func (s *s3Storage) Delete(ctx context.Context, objectKey string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(objectKey),
	})
	return err
}

func (s *s3Storage) Exists(ctx context.Context, objectKey string) (bool, error) {
	_, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(objectKey),
	})
	if err == nil {
		return true, nil
	}

	return false, nil
}

func (s *s3Storage) GetObjectURL(ctx context.Context, objectKey string) (string, error) {
	input := &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(objectKey),
	}

	presigner := s3.NewPresignClient(s.client)
	out, err := presigner.PresignGetObject(ctx, input)
	if err != nil {
		return "", fmt.Errorf("failed to generate object url: %w", err)
	}

	return out.URL, nil
}

func (s *s3Storage) GetViewURL(ctx context.Context, objectKey string, filename string) (string, error) {
	input := &s3.GetObjectInput{
		Bucket:                     aws.String(s.bucket),
		Key:                        aws.String(objectKey),
		ResponseContentType:        aws.String("application/pdf"),
		ResponseContentDisposition: aws.String(buildInlineDisposition(filename)),
	}

	presigner := s3.NewPresignClient(s.client)
	out, err := presigner.PresignGetObject(ctx, input)
	if err != nil {
		return "", fmt.Errorf("failed to generate view url: %w", err)
	}

	return out.URL, nil
}

func (s *s3Storage) GetDownloadURL(ctx context.Context, objectKey string, filename string) (string, error) {
	input := &s3.GetObjectInput{
		Bucket:                     aws.String(s.bucket),
		Key:                        aws.String(objectKey),
		ResponseContentDisposition: aws.String(buildAttachmentDisposition(filename)),
	}

	presigner := s3.NewPresignClient(s.client)
	out, err := presigner.PresignGetObject(ctx, input)
	if err != nil {
		return "", fmt.Errorf("failed to generate download url: %w", err)
	}

	return out.URL, nil
}

func buildInlineDisposition(filename string) string {
	name := sanitizeFilename(filename)
	if name == "" {
		return "inline"
	}
	return fmt.Sprintf(`inline; filename="%s"`, name)
}

func buildAttachmentDisposition(filename string) string {
	name := sanitizeFilename(filename)
	if name == "" {
		return "attachment"
	}
	return fmt.Sprintf(`attachment; filename="%s"`, name)
}

func sanitizeFilename(filename string) string {
	name := strings.TrimSpace(filename)
	name = strings.ReplaceAll(name, `"`, "")
	return name
}

func defaultRegion(region string) string {
	r := strings.TrimSpace(region)
	if r == "" {
		return "us-east-1"
	}
	return r
}

func defaultContentType(ct string) string {
	ct = strings.TrimSpace(ct)
	if ct == "" {
		return "application/octet-stream"
	}
	return ct
}
