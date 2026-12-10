package models

type KafkaProducerMessage struct {
	PhotoID   string `json:"photo_id"`
	Bucket    string `json:"bucket"`
	Key       string `json:"key"`
	ETag      string `json:"etag"`
	VersionID string `json:"versionId,omitempty"`
}
type UploadedImage struct {
	Key         string `json:"key"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
	ETag        string `json:"etag"`
	VersionID   string `json:"versionId,omitempty"`
}
