package api

import (
	"context"

	"soularr-go/internal/model"
)

type LidarrAPI interface {
	MissingAlbums(ctx context.Context) ([]model.Album, error)
	Tracks(ctx context.Context, albumID int) ([]model.Track, error)
	Album(ctx context.Context, albumID int) (model.Album, error)
	ManualImport(ctx context.Context, folder string, artistID int) ([]ManualImportResource, error)
	StartManualImport(ctx context.Context, files []ManualImportFile) (CommandResource, error)
	Command(ctx context.Context, id int) (CommandResource, error)
}

type SlskdAPI interface {
	StartSearch(ctx context.Context, request SearchRequest) (Search, error)
	Search(ctx context.Context, id string) (Search, error)
	UserEndpoint(ctx context.Context, username string) error
	EnqueueBatch(ctx context.Context, request BatchRequest) (BatchResponse, error)
	Batch(ctx context.Context, id string) (Batch, error)
}
