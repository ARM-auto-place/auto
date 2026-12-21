//go:build integration

package postgres

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/ARM-auto-place/auto/pkg/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestCardStatusAndOwner(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires an isolated migrated cars database")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	owner := uuid.New()
	brand, model := "QA", "Test"
	price := uint64(1200000)
	params := models.CarInfo{Mark: &brand, Model: &model, BuildYear: 2020, TypePower: "horsepower", VIN: uuid.NewString()[:17], Price: &price, Release: true}
	id, err := insertAutoCard(ctx, pool, owner, params, []string{})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(ctx, "DELETE FROM cars.car WHERE id=$1", id)
	if _, err = insertAutoCard(ctx, pool, owner, params, []string{}); !errors.Is(err, ErrDuplicateVIN) {
		t.Fatalf("expected duplicate VIN, got %v", err)
	}
	card, err := selectCarInfo(ctx, pool, owner, id)
	if err != nil || card.CarID != id || card.Status != models.StatusActive || card.SellerID != owner || card.IsUserCar == nil || !*card.IsUserCar || card.IsFavorite == nil || *card.IsFavorite {
		t.Fatalf("unexpected owner card %+v, %v", card, err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err = selectAllCarCards(ctx, tx); err != nil {
		t.Fatal(err)
	}
	if err = updateCardStatus(ctx, pool, id, models.StatusSold); err != nil {
		t.Fatal(err)
	}
	card, err = selectCarInfo(ctx, pool, uuid.New(), id)
	if err != nil || card.Status != models.StatusSold || card.IsUserCar == nil || *card.IsUserCar {
		t.Fatalf("unexpected viewer card %+v, %v", card, err)
	}
	if _, err = selectCarInfo(ctx, pool, owner, uuid.New()); !errors.Is(err, ErrCarNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}
