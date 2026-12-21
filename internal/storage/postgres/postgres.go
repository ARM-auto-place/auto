package postgres

import (
	"context"
	"errors"
	"time"

	publicModels "github.com/ARM-auto-place/auto/pkg/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog"
)

var defaultTimeout = 5 * time.Second

var ErrCarNotFound = errors.New("car not found")

type AutoStorage interface {
	GetCars(ctx context.Context) (cars []publicModels.Cars, err error)
	GetCarInfo(ctx context.Context, userID, carID uuid.UUID) (cars publicModels.CarInfo, err error)
	CreateAuto(ctx context.Context, userID uuid.UUID, params publicModels.CarInfo, images []string) (carID uuid.UUID, err error)
	UpdateAutoInfo(ctx context.Context, userID uuid.UUID, carID uuid.UUID, params publicModels.UpdateCarInfo) error
	GetListMyFavoriteCars(ctx context.Context, userID uuid.UUID) (cars []publicModels.Cars, err error)
	GetListMyCars(ctx context.Context, userID uuid.UUID) (cars []publicModels.Cars, err error)
	GetCarCards(ctx context.Context, t pgx.Tx) (cars []publicModels.CarInfo, err error)
	UpdateStatus(ctx context.Context, carID uuid.UUID, status publicModels.CardStatus) error
}
type storage struct {
	connectManager ConnectManager
	logger         zerolog.Logger
}

func NewAutoStorage(logger zerolog.Logger, connectManager ConnectManager) AutoStorage {
	return &storage{
		connectManager: connectManager,
		logger:         logger,
	}
}

func (s *storage) GetCars(ctx context.Context) (cars []publicModels.Cars, err error) {
	conn := s.connectManager.GetReplicaConn()
	return selectCars(ctx, conn)
}
func (s *storage) GetListMyFavoriteCars(ctx context.Context, userID uuid.UUID) (cars []publicModels.Cars, err error) {
	conn := s.connectManager.GetReplicaConn()
	return selectMyFavoriteCars(ctx, conn, userID)
}
func (s *storage) GetListMyCars(ctx context.Context, userID uuid.UUID) (cars []publicModels.Cars, err error) {
	conn := s.connectManager.GetReplicaConn()
	return selectMyCars(ctx, conn, userID)
}
func (s *storage) GetCarInfo(ctx context.Context, userID, carID uuid.UUID) (car publicModels.CarInfo, err error) {
	conn := s.connectManager.GetReplicaConn()
	return selectCarInfo(ctx, conn, userID, carID)
}
func (s *storage) CreateAuto(ctx context.Context, userID uuid.UUID, params publicModels.CarInfo, images []string) (carID uuid.UUID, err error) {
	conn := s.connectManager.GetMasterConn()
	return insertAutoCard(ctx, conn, userID, params, images)
}

func (s *storage) UpdateAutoInfo(ctx context.Context, userID uuid.UUID, carID uuid.UUID, params publicModels.UpdateCarInfo) error {
	conn := s.connectManager.GetMasterConn()
	return updateAutoInfo(ctx, conn, userID, carID, params)
}
func (s *storage) GetCarCards(ctx context.Context, t pgx.Tx) (cars []publicModels.CarInfo, err error) {
	return selectAllCarCards(ctx, t)
}
func (s *storage) UpdateStatus(ctx context.Context, carID uuid.UUID, status publicModels.CardStatus) error {
	conn := s.connectManager.GetMasterConn()
	return updateCardStatus(ctx, conn, carID, status)
}
