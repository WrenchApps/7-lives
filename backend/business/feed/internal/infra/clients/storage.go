package clients

import (
	"context"
	"errors"
	"os"
	"wrench/storage"
	"wrench/storage/local"
	"wrench/storage/s3"
)

func Open(ctx context.Context) (storage.Storage, error) {
	switch os.Getenv("MEDIA_PROVIDER") {
	case "local":
		return local.New(os.Getenv("MEDIA_PATH"))
	case "s3":
		return s3.New(ctx, s3.Options{Bucket: os.Getenv("MEDIA_BUCKET"), Region: os.Getenv("MEDIA_REGION"), Endpoint: os.Getenv("MEDIA_ENDPOINT"), PathStyle: os.Getenv("MEDIA_PATH_STYLE") == "true"})
	default:
		return nil, errors.New("unknown MEDIA_PROVIDER")
	}
}
