package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	internalModels "github.com/ARM-auto-place/auto/internal/models"
	"github.com/ARM-auto-place/auto/internal/storage/postgres"
	"github.com/ARM-auto-place/auto/pkg/interfaces/externalapi"
	publicModels "github.com/ARM-auto-place/auto/pkg/models"
	publicErrors "github.com/ARM-auto-place/auto/pkg/models/errors"
	"github.com/ARM-auto-place/libs/pkg/worker/poll_worker"
	"github.com/Scorpio69t/rustfs-go"
	"github.com/Scorpio69t/rustfs-go/object"
	russtfsTypes "github.com/Scorpio69t/rustfs-go/types"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

type authAPIService struct {
	logger             zerolog.Logger
	storage            postgres.AutoStorage
	kafkaProducer      poll_worker.Producer
	kafkaProducerTopic string
	s3client           *rustfs.Client
	s3Backet           string
}

func NewPayAPIService(
	logger zerolog.Logger,
	storage postgres.AutoStorage,
	kafkaProducer poll_worker.Producer,
	kafkaProducerTopic string,
	s3client *rustfs.Client,
	s3Backet string,
) externalapi.AutoApi {
	return &authAPIService{
		logger:             logger,
		storage:            storage,
		kafkaProducer:      kafkaProducer,
		kafkaProducerTopic: kafkaProducerTopic,
		s3client:           s3client,
		s3Backet:           s3Backet,
	}
}
func (a *authAPIService) GetCars(ctx context.Context, userID uuid.UUID) (cars []publicModels.Cars, err error) {
	a.logger.Info().Msg("call get cars")
	cars, err = a.storage.GetCars(ctx)
	if err != nil {
		return nil, err
	}
	return cars, nil
}
func (a *authAPIService) GetCarInfo(ctx context.Context, userID uuid.UUID, carID uuid.UUID) (car publicModels.CarInfo, err error) {
	a.logger.Info().Msg("call get car info")
	car, err = a.storage.GetCarInfo(ctx, userID, carID)
	if errors.Is(err, postgres.ErrCarNotFound) {
		return publicModels.CarInfo{}, publicErrors.NotFound()
	}
	if err != nil {
		return publicModels.CarInfo{}, err
	}

	return car, nil
}
func (a *authAPIService) CreateAuto(ctx context.Context, userID uuid.UUID, params publicModels.CarInfo) (carID uuid.UUID, err error) {
	a.logger.Info().Msg("call create auto card")
	images, err := a.uploadPhoto(ctx, params.Images)
	if err != nil {
		return uuid.Nil, publicErrors.InternalServerError().WithWrapped(err, "could not save car images")
	}
	imageKeys := make([]string, len(images))
	for idx, image := range images {
		imageKeys[idx] = image.Key
		if err := a.sendMessagesToKafka(ctx, internalModels.KafkaProducerMessage{
			PhotoID:    image.PhotoID,
			Bucket:     a.s3Backet,
			Key:        image.Key,
			SourceETag: image.ETag,
			VersionID:  image.VersionID,
		}); err != nil {
			a.logger.Error().Err(err).
				Str("topic", a.kafkaProducerTopic).
				Str("photoID", image.PhotoID).
				Str("objectKey", image.Key).
				Msg("failed to publish photo upload event")
		}
	}
	carID, err = a.storage.CreateAuto(ctx, userID, params, imageKeys)
	if errors.Is(err, postgres.ErrDuplicateVIN) {
		return uuid.Nil, publicErrors.DuplicateVIN()
	}
	if err != nil {
		return uuid.Nil, err
	}

	return carID, nil
}

func (a *authAPIService) UpdateAutoInfo(ctx context.Context, userID uuid.UUID, carID uuid.UUID, params publicModels.UpdateCarInfo) error {
	a.logger.Info().Msg("call update auto card")
	err := a.storage.UpdateAutoInfo(ctx, userID, carID, params)
	if errors.Is(err, postgres.ErrDuplicateVIN) {
		return publicErrors.DuplicateVIN()
	}
	if errors.Is(err, postgres.ErrCarNotFound) {
		return publicErrors.NotFound()
	}
	return err
}
func (a *authAPIService) sendMessagesToKafka(ctx context.Context, message internalModels.KafkaProducerMessage) error {
	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("marshal photo upload event: %w", err)
	}

	if err = a.kafkaProducer.Produce(
		ctx,
		a.kafkaProducerTopic,
		[]byte(message.PhotoID),
		data,
	); err != nil {
		return fmt.Errorf("produce to Kafka: %w", err)
	}

	return nil
}
func (a *authAPIService) uploadPhoto(ctx context.Context, images json.RawMessage) ([]internalModels.UploadedImage, error) {
	var imgs []string
	if err := json.Unmarshal(images, &imgs); err != nil {
		return nil, fmt.Errorf("unmarshal images: %w", err)
	}

	if len(imgs) == 0 {
		return nil, nil
	}
	result := make([]internalModels.UploadedImage, 0, len(imgs))
	for i, img := range imgs {
		uploaded, err := a.uploadImage(ctx, img)
		if err != nil {
			return nil, fmt.Errorf("upload image %d: %w", i, err)
		}

		result = append(result, uploaded)
	}

	return result, nil
}
func (a *authAPIService) uploadImage(
	ctx context.Context,
	raw string,
) (internalModels.UploadedImage, error) {
	var result internalModels.UploadedImage

	parts := strings.SplitN(raw, ",", 2)
	if len(parts) != 2 {
		return result, fmt.Errorf("invalid base64 image format")
	}

	header := parts[0]

	if !strings.HasPrefix(header, "data:image/") ||
		!strings.HasSuffix(header, ";base64") {
		return result, fmt.Errorf("unsupported image format")
	}

	contentType := strings.TrimSuffix(
		strings.TrimPrefix(header, "data:"),
		";base64",
	)

	switch contentType {
	case "image/jpeg", "image/png", "image/webp":
	default:
		return result, fmt.Errorf("unsupported content type: %s", contentType)
	}

	decoded, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return result, fmt.Errorf("decode base64: %w", err)
	}

	const maxImageSize = 10 << 20 // 10 MB

	if len(decoded) == 0 || len(decoded) > maxImageSize {
		return result, fmt.Errorf("invalid image size")
	}

	detectedType := http.DetectContentType(decoded)
	if detectedType != contentType {
		return result, fmt.Errorf(
			"content type mismatch: declared %s, detected %s",
			contentType,
			detectedType,
		)
	}

	ext := map[string]string{
		"image/jpeg": ".jpg",
		"image/png":  ".png",
		"image/webp": ".webp",
	}[contentType]

	photoID := uuid.NewString()
	key := fmt.Sprintf("images/%s%s", photoID, ext)

	// Загружаем в RustFS.
	infoFile, err := a.upload(
		ctx,
		key,
		decoded,
		contentType,
	)
	if err != nil {
		return result, fmt.Errorf("upload to rustfs: %w", err)
	}

	return internalModels.UploadedImage{
		PhotoID:     photoID,
		Key:         key,
		ContentType: contentType,
		Size:        int64(len(decoded)),
		ETag:        infoFile.ETag,
		VersionID:   infoFile.VersionID,
	}, nil
}
func (a *authAPIService) upload(
	ctx context.Context,
	key string,
	data []byte,
	contentType string,
) (*russtfsTypes.UploadInfo, error) {
	info, err := a.s3client.Object().Put(
		ctx,
		a.s3Backet,
		key,
		bytes.NewReader(data),
		int64(len(data)),
		object.WithContentType(contentType),
	)
	if err != nil {
		return nil, fmt.Errorf("upload file to rustfs: %w", err)
	}

	return &info, nil
}
