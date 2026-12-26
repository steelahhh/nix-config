package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"soularr-go/internal/model"
)

const lidarrPageSize = 100

type Quality struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Revision struct {
	Version int `json:"version"`
	Real    int `json:"real"`
}

type QualityModel struct {
	Quality  Quality  `json:"quality"`
	Revision Revision `json:"revision"`
}

type ManualImportRejection struct {
	Reason string `json:"reason"`
	Type   string `json:"type"`
}

type Rejection = ManualImportRejection

type ManualImportResource struct {
	ID                      int                     `json:"id"`
	Path                    string                  `json:"path"`
	Name                    string                  `json:"name"`
	Size                    int64                   `json:"size"`
	Artist                  model.Artist            `json:"artist"`
	Album                   model.Album             `json:"album"`
	AlbumReleaseID          int                     `json:"albumReleaseId"`
	Tracks                  []model.Track           `json:"tracks"`
	TrackIDs                []int                   `json:"trackIds"`
	Quality                 QualityModel            `json:"quality"`
	ReleaseGroup            string                  `json:"releaseGroup"`
	IndexerFlags            int                     `json:"indexerFlags"`
	DownloadID              string                  `json:"downloadId"`
	AdditionalFile          bool                    `json:"additionalFile"`
	ReplaceExistingFiles    bool                    `json:"replaceExistingFiles"`
	DisableReleaseSwitching bool                    `json:"disableReleaseSwitching"`
	Rejections              []ManualImportRejection `json:"rejections"`
}

type ManualImportFile struct {
	Path                    string       `json:"path"`
	ArtistID                int          `json:"artistId"`
	AlbumID                 int          `json:"albumId"`
	AlbumReleaseID          int          `json:"albumReleaseId"`
	TrackIDs                []int        `json:"trackIds"`
	Quality                 QualityModel `json:"quality"`
	ReleaseGroup            string       `json:"releaseGroup"`
	IndexerFlags            int          `json:"indexerFlags"`
	DownloadID              string       `json:"downloadId,omitempty"`
	DisableReleaseSwitching bool         `json:"disableReleaseSwitching"`
}

type ManualImportCommand struct {
	Name                 string             `json:"name"`
	Files                []ManualImportFile `json:"files"`
	ImportMode           string             `json:"importMode"`
	ReplaceExistingFiles bool               `json:"replaceExistingFiles"`
}

type CommandResource struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	Message   string `json:"message"`
	Exception string `json:"exception"`
}

type LidarrClient struct {
	client *httpClient
}

func NewLidarrClient(baseURL, apiKey string, clients ...*http.Client) *LidarrClient {
	return &LidarrClient{client: newHTTPClient(baseURL, apiKey, "X-Api-Key", clients)}
}

func (c *LidarrClient) MissingAlbums(ctx context.Context) ([]model.Album, error) {
	albums := make([]model.Album, 0)
	for page := 1; ; page++ {
		query := url.Values{}
		query.Set("page", strconv.Itoa(page))
		query.Set("pageSize", strconv.Itoa(lidarrPageSize))
		query.Set("includeArtist", "true")
		query.Set("monitored", "true")

		var pageData lidarrAlbumPage
		if err := c.client.request(ctx, http.MethodGet, "/api/v1/wanted/missing", query, nil, &pageData); err != nil {
			return nil, err
		}
		records, totalRecords, totalPages, responsePageSize := pageData.values()
		albums = append(albums, records...)
		if len(records) == 0 {
			break
		}
		if totalRecords > 0 && (len(albums) >= totalRecords || page >= totalRecords) {
			break
		}
		if totalPages > 0 && page >= totalPages {
			break
		}
		if totalRecords == 0 && totalPages == 0 && len(records) < responsePageSize {
			break
		}
	}
	return albums, nil
}

func (c *LidarrClient) Tracks(ctx context.Context, albumID int) ([]model.Track, error) {
	query := url.Values{}
	query.Set("albumId", strconv.Itoa(albumID))
	var tracks []model.Track
	if err := c.client.request(ctx, http.MethodGet, "/api/v1/track", query, nil, &tracks); err != nil {
		return nil, err
	}
	return tracks, nil
}

func (c *LidarrClient) Album(ctx context.Context, albumID int) (model.Album, error) {
	query := url.Values{}
	query.Set("albumIds", strconv.Itoa(albumID))
	var albums []model.Album
	if err := c.client.request(ctx, http.MethodGet, "/api/v1/album", query, nil, &albums); err != nil {
		return model.Album{}, err
	}
	if len(albums) != 1 {
		return model.Album{}, fmt.Errorf("lidarr album %d: expected one album, got %d", albumID, len(albums))
	}
	return albums[0], nil
}

func (c *LidarrClient) ManualImport(ctx context.Context, folder string, artistID int) ([]ManualImportResource, error) {
	query := url.Values{}
	query.Set("folder", folder)
	query.Set("artistId", strconv.Itoa(artistID))
	query.Set("filterExistingFiles", "true")
	query.Set("replaceExistingFiles", "true")
	var resources []ManualImportResource
	if err := c.client.request(ctx, http.MethodGet, "/api/v1/manualimport", query, nil, &resources); err != nil {
		return nil, err
	}
	return resources, nil
}

func (c *LidarrClient) StartManualImport(ctx context.Context, files []ManualImportFile) (CommandResource, error) {
	if files == nil {
		files = []ManualImportFile{}
	}
	command := ManualImportCommand{
		Name:                 "ManualImport",
		Files:                files,
		ImportMode:           "copy",
		ReplaceExistingFiles: false,
	}
	var resource CommandResource
	if err := c.client.request(ctx, http.MethodPost, "/api/v1/command", nil, command, &resource, http.StatusOK, http.StatusCreated, http.StatusAccepted); err != nil {
		return CommandResource{}, err
	}
	return resource, nil
}

func (c *LidarrClient) Command(ctx context.Context, id int) (CommandResource, error) {
	var resource CommandResource
	path := "/api/v1/command/" + strconv.Itoa(id)
	if err := c.client.request(ctx, http.MethodGet, path, nil, nil, &resource); err != nil {
		return CommandResource{}, err
	}
	return resource, nil
}

type lidarrAlbumPage struct {
	Page         int           `json:"page"`
	PageSize     int           `json:"pageSize"`
	TotalRecords int           `json:"totalRecords"`
	TotalPages   int           `json:"totalPages"`
	Records      []model.Album `json:"records"`
	Paging       *lidarrPaging `json:"paging"`
}

type lidarrPaging struct {
	Page         int           `json:"page"`
	PageSize     int           `json:"pageSize"`
	TotalRecords int           `json:"totalRecords"`
	TotalPages   int           `json:"totalPages"`
	Records      []model.Album `json:"records"`
}

func (p lidarrAlbumPage) values() ([]model.Album, int, int, int) {
	records := p.Records
	totalRecords := p.TotalRecords
	totalPages := p.TotalPages
	pageSize := p.PageSize
	if p.Paging != nil {
		if len(records) == 0 {
			records = p.Paging.Records
		}
		if totalRecords == 0 {
			totalRecords = p.Paging.TotalRecords
		}
		if totalPages == 0 {
			totalPages = p.Paging.TotalPages
		}
		if pageSize == 0 {
			pageSize = p.Paging.PageSize
		}
	}
	if pageSize <= 0 {
		pageSize = lidarrPageSize
	}
	return records, totalRecords, totalPages, pageSize
}

var _ LidarrAPI = (*LidarrClient)(nil)
