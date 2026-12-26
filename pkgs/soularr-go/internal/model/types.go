package model

import "time"

type State string

const (
	StateDiscovering   State = "discovering"
	StateSearching     State = "searching"
	StateReview        State = "review"
	StateQueued        State = "queued"
	StateDownloading   State = "downloading"
	StateReadyToImport State = "ready_to_import"
	StateImporting     State = "importing"
	StateImported      State = "imported"
	StateFailed        State = "failed"
)

type Artist struct {
	ID         int    `json:"id"`
	ArtistName string `json:"artistName"`
	Monitored  bool   `json:"monitored"`
}

type Medium struct {
	MediumNumber int    `json:"mediumNumber"`
	MediumName   string `json:"mediumName"`
	MediumFormat string `json:"mediumFormat"`
}

type AlbumStatistics struct {
	TrackFileCount  int   `json:"trackFileCount"`
	TrackCount      int   `json:"trackCount"`
	TotalTrackCount int   `json:"totalTrackCount"`
	SizeOnDisk      int64 `json:"sizeOnDisk"`
}

func (s AlbumStatistics) Complete() bool {
	return s.TrackCount > 0 && s.TrackFileCount >= s.TrackCount
}

type Album struct {
	ID             int             `json:"id"`
	ArtistID       int             `json:"artistId"`
	Title          string          `json:"title"`
	Disambiguation string          `json:"disambiguation"`
	Monitored      bool            `json:"monitored"`
	Artist         Artist          `json:"artist"`
	Media          []Medium        `json:"media"`
	Statistics     AlbumStatistics `json:"statistics"`
	Tracks         []Track         `json:"-"`
}

type Track struct {
	ID                  int    `json:"id"`
	AlbumID             int    `json:"albumId"`
	ArtistID            int    `json:"artistId"`
	Title               string `json:"title"`
	TrackNumber         string `json:"trackNumber"`
	AbsoluteTrackNumber int    `json:"absoluteTrackNumber"`
	MediumNumber        int    `json:"mediumNumber"`
	HasFile             bool   `json:"hasFile"`
}

type FileRef struct {
	Username         string `json:"username"`
	RemotePath       string `json:"remotePath"`
	LocalPath        string `json:"localPath,omitempty"`
	Size             int64  `json:"size"`
	State            string `json:"state,omitempty"`
	BytesTransferred int64  `json:"bytesTransferred,omitempty"`
	Destination      string `json:"destination,omitempty"`
	PathAlternate    bool   `json:"pathAlternate,omitempty"`
}

type Rejection struct {
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

type Candidate struct {
	ID          string      `json:"id"`
	Username    string      `json:"username"`
	Folder      string      `json:"folder"`
	Files       []FileRef   `json:"files"`
	Score       int         `json:"score"`
	Acceptable  bool        `json:"acceptable"`
	NeedsReview bool        `json:"needsReview"`
	Reasons     []string    `json:"reasons"`
	Rejections  []Rejection `json:"rejections"`
}

type QueryAttempt struct {
	Query            string         `json:"query"`
	Shape            string         `json:"shape,omitempty"`
	SearchID         string         `json:"searchId,omitempty"`
	RawResults       int            `json:"rawResults"`
	UsableCandidates int            `json:"usableCandidates"`
	Rejections       map[string]int `json:"rejections"`
	Error            string         `json:"error,omitempty"`
	StartedAt        time.Time      `json:"startedAt"`
	CompletedAt      time.Time      `json:"completedAt"`
}

type AlbumRecord struct {
	AlbumID          int            `json:"albumId"`
	ArtistName       string         `json:"artistName"`
	AlbumTitle       string         `json:"albumTitle"`
	State            State          `json:"state"`
	Selected         *Candidate     `json:"selected,omitempty"`
	BatchID          string         `json:"batchId,omitempty"`
	BatchIDs         []string       `json:"batchIds,omitempty"`
	Destination      string         `json:"destination,omitempty"`
	TransferFailures int            `json:"transferFailures"`
	PeerFailures     map[string]int `json:"peerFailures,omitempty"`
	ExcludedUsers    []string       `json:"excludedUsers,omitempty"`
	Attempts         []QueryAttempt `json:"attempts,omitempty"`
	LastError        string         `json:"lastError,omitempty"`
	NextRetry        *time.Time     `json:"nextRetry,omitempty"`
	ImportAttempts   int            `json:"importAttempts"`
	RetryCount       int            `json:"retryCount"`
	UpdatedAt        time.Time      `json:"updatedAt"`
}
