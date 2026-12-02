package archiveworker

import (
	"context"
	"time"

	"github.com/ARM-auto-place/auto/internal/repo"
	"github.com/ARM-auto-place/auto/pkg/models"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog"
)

type Archiveworker struct {
	logger zerolog.Logger
	repo   repo.ArchiveRepo
}

func NewArchiveworker(log zerolog.Logger, archiveRepo repo.ArchiveRepo) *Archiveworker {
	return &Archiveworker{
		logger: log,
		repo:   archiveRepo,
	}
}
func (a *Archiveworker) Process(ctx context.Context, carInfo models.CarInfo, _ *pgx.Tx) (*models.CarInfo, error) {
	if carInfo.UpdatedAt.Before(time.Now().AddDate(0, 0, -30)) && carInfo.CreatedAt.Before(time.Now().AddDate(0, 0, -30)) && carInfo.Status != models.StatusSold {
		carInfo.Status = models.StatusArchived
		return &carInfo, nil
	}
	return nil, nil
}
