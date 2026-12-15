package models

type KafkaProducerMessage struct {
	PhotoID    string `json:"photo_id"`
	Bucket     string `json:"bucket"`
	Key        string `json:"key"`
	SourceETag string `json:"source_etag,omitempty"`
	VersionID  string `json:"version_id,omitempty"`
}
type UploadedImage struct {
	PhotoID     string `json:"photo_id"`
	Key         string `json:"key"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
	ETag        string `json:"etag"`
	VersionID   string `json:"versionId,omitempty"`
}
