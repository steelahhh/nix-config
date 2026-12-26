package match

type Policy struct {
	IgnoredUsers      []string `json:"ignoredUsers"`
	AcceptedCountries []string `json:"acceptedCountries"`
	AcceptedFormats   []string `json:"acceptedFormats"`
	TitleBlacklist    []string `json:"titleBlacklist"`
	SearchBlacklist   []string `json:"searchBlacklist"`
	AllowedExtensions []string `json:"allowedExtensions"`
	MaximumPeerQueue  int64    `json:"maximumPeerQueue"`
}

type Response struct {
	Username    string `json:"username"`
	Country     string `json:"country"`
	QueueLength int64  `json:"queueLength"`
	UploadSpeed int64  `json:"uploadSpeed"`
	Files       []File `json:"files"`
	LockedFiles []File `json:"lockedFiles"`
}

type File struct {
	RemoteFilename string `json:"filename"`
	Filename       string `json:"remoteFilename,omitempty"`
	Size           int64  `json:"size"`
	Extension      string `json:"extension"`
	BitRate        int    `json:"bitRate"`
	Bitrate        int    `json:"bitrate,omitempty"`
	BitDepth       int    `json:"bitDepth"`
	SampleRate     int    `json:"sampleRate"`
	IsLocked       bool   `json:"isLocked"`
	Locked         bool   `json:"locked,omitempty"`
}
