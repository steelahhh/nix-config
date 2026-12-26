package api

import (
	"context"
	"net/http"
	"net/url"
)

type SearchRequest struct {
	SearchText             string `json:"searchText"`
	SearchTimeout          int    `json:"searchTimeout"`
	MaximumPeerQueueLength int    `json:"maximumPeerQueueLength"`
	MinimumPeerUploadSpeed int    `json:"minimumPeerUploadSpeed"`
	ResponseLimit          int    `json:"responseLimit"`
	FileLimit              int    `json:"fileLimit"`
	FilterResponses        bool   `json:"filterResponses"`
}

type Search struct {
	ID            string     `json:"id"`
	SearchText    string     `json:"searchText"`
	State         string     `json:"state"`
	ResponseCount int        `json:"responseCount"`
	FileCount     int        `json:"fileCount"`
	Responses     []Response `json:"responses"`
}

type Response struct {
	Username          string `json:"username"`
	Files             []File `json:"files"`
	LockedFiles       []File `json:"lockedFiles"`
	QueueLength       int64  `json:"queueLength"`
	UploadSpeed       int    `json:"uploadSpeed"`
	HasFreeUploadSlot bool   `json:"hasFreeUploadSlot"`
}

type File struct {
	Filename          string `json:"filename"`
	Size              int64  `json:"size"`
	Extension         string `json:"extension"`
	BitRate           int    `json:"bitRate"`
	BitDepth          int    `json:"bitDepth"`
	SampleRate        int    `json:"sampleRate"`
	IsVariableBitRate bool   `json:"isVariableBitRate"`
	IsLocked          bool   `json:"isLocked"`
}

type BatchRequest struct {
	ID       string       `json:"id,omitempty"`
	SearchID string       `json:"searchId,omitempty"`
	Username string       `json:"username"`
	Files    []BatchFile  `json:"files"`
	Options  BatchOptions `json:"options"`
}

type BatchFile struct {
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
}

type BatchOptions struct {
	Destination string `json:"destination,omitempty"`
	ExternalID  string `json:"externalId,omitempty"`
}

type BatchResponse struct {
	Batch    Batch          `json:"batch"`
	Failures []BatchFailure `json:"failures"`
}

type BatchFailure struct {
	Filename string `json:"filename"`
	Message  string `json:"message"`
}

type Batch struct {
	ID        string       `json:"id"`
	SearchID  string       `json:"searchId"`
	Username  string       `json:"username"`
	Transfers []Transfer   `json:"transfers"`
	Options   BatchOptions `json:"options"`
}

type Transfer struct {
	ID               string `json:"id"`
	Username         string `json:"username"`
	Filename         string `json:"filename"`
	Size             int64  `json:"size"`
	BytesTransferred int64  `json:"bytesTransferred"`
	State            string `json:"state"`
	StateDescription string `json:"stateDescription"`
	Exception        string `json:"exception"`
	Removed          bool   `json:"removed"`
}

type SlskdClient struct {
	client *httpClient
}

func NewSlskdClient(baseURL, apiKey string, clients ...*http.Client) *SlskdClient {
	return &SlskdClient{client: newHTTPClient(baseURL, apiKey, "X-API-Key", clients)}
}

func (c *SlskdClient) StartSearch(ctx context.Context, request SearchRequest) (Search, error) {
	var search Search
	if err := c.client.request(ctx, http.MethodPost, "/api/v0/searches", nil, request, &search); err != nil {
		return Search{}, err
	}
	return search, nil
}

func (c *SlskdClient) Search(ctx context.Context, id string) (Search, error) {
	query := url.Values{}
	query.Set("includeResponses", "true")
	var search Search
	path := "/api/v0/searches/" + url.PathEscape(id)
	if err := c.client.request(ctx, http.MethodGet, path, query, nil, &search); err != nil {
		return Search{}, err
	}
	return search, nil
}

func (c *SlskdClient) UserEndpoint(ctx context.Context, username string) error {
	path := "/api/v0/users/" + url.PathEscape(username) + "/endpoint"
	return c.client.request(ctx, http.MethodGet, path, nil, nil, nil)
}

func (c *SlskdClient) EnqueueBatch(ctx context.Context, request BatchRequest) (BatchResponse, error) {
	var response BatchResponse
	path := "/api/v0/transfers/downloads/batches"
	if err := c.client.request(ctx, http.MethodPost, path, nil, request, &response, http.StatusOK, http.StatusCreated, http.StatusMultiStatus); err != nil {
		return BatchResponse{}, err
	}
	return response, nil
}

func (c *SlskdClient) Batch(ctx context.Context, id string) (Batch, error) {
	var batch Batch
	path := "/api/v0/transfers/downloads/batches/" + url.PathEscape(id)
	if err := c.client.request(ctx, http.MethodGet, path, nil, nil, &batch); err != nil {
		return Batch{}, err
	}
	return batch, nil
}

var _ SlskdAPI = (*SlskdClient)(nil)
