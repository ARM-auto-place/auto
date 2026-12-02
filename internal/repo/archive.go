package repo

import (
	"context"
	"fmt"

	"github.com/ARM-auto-place/auto/internal/storage/postgres"
	"github.com/ARM-auto-place/auto/pkg/models"
	"github.com/ARM-auto-place/libs/pkg/worker"
	"github.com/jackc/pgx/v5"
)

type archiveRepo struct {
	storage postgres.AutoStorage
}
type ArchiveRepo interface {
	worker.Writer[models.CarInfo]
	worker.Reader[models.CarInfo]
}

func (a *archiveRepo) Write(ctx context.Context, result models.CarInfo, _ *pgx.Tx) error {
	if err := a.storage.UpdateStatus(ctx, result.CarID, result.Status); err != nil {
		return err
	}
	return nil
}
func (a *archiveRepo) Read(ctx context.Context, _ uint64, tx *pgx.Tx) ([]models.CarInfo, error) {
	if tx == nil {
		return nil, fmt.Errorf("tx is nil")
	}

	cars, err := a.storage.GetCarCards(ctx, *tx)
	if err != nil {
		return nil, fmt.Errorf("storage.GetCompensate: %w", err)
	}
	if cars == nil {
		return nil, nil
	}

	return cars, nil
}
func (a *archiveRepo) Update(context.Context, models.CarInfo) error {

	return nil
}

func NewArchiveRepo(storage postgres.AutoStorage) ArchiveRepo {
	return &archiveRepo{
		storage: storage,
	}
}
