package domain

import "context"

type UrlStorage interface {
	Save(ctx context.Context, url Url) (string, error)
	FindById(ctx context.Context, id string) (Url, error)
}
