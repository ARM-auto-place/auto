package postgres

import (
	"context"
	_ "embed"
	"errors"
	"fmt"

	publicModels "github.com/ARM-auto-place/auto/pkg/models"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed sql/selectCars.sql
var sqlSelectCars string

//go:embed sql/selectMyCars.sql
var sqlSelectMyCars string

//go:embed sql/sqlselectMyFavoriteCars.sql
var sqlselectMyFavoriteCars string

//go:embed sql/selectCarInfo.sql
var sqlSelectCarInfo string

//go:embed sql/insertAutoCard.sql
var sqlInsertAutoCard string

//go:embed sql/updateAutoInfo.sql
var sqlUpdateAutoInfo string

//go:embed sql/updateAutoPrice.sql
var sqlUpdateAutoPrice string

//go:embed sql/selectAllCarCards.sql
var sqlselectAllCarCards string

//go:embed sql/updateStatusAutoCard.sql
var sqlupdateStatusAutoCard string

func selectCars(ctx context.Context, conn *pgxpool.Pool) ([]publicModels.Cars, error) {
	internalCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()
	rows, err := conn.Query(internalCtx, sqlSelectCars)
	if err != nil {
		return nil, fmt.Errorf("postgresql: %w", err)
	}
	defer rows.Close()

	var res []publicModels.Cars
	for rows.Next() {
		var p publicModels.Cars
		err = rows.Scan(
			&p.CarID,
			&p.Mark,
			&p.Model,
			&p.Kilometre,
			&p.Price,
			&p.Images,
		)
		if err != nil {
			return nil, fmt.Errorf("postgresql: %w", err)
		}
		res = append(res, p)
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("while processing results row: %w", rows.Err())
	}
	return res, nil
}
func selectMyFavoriteCars(ctx context.Context, conn *pgxpool.Pool, userID uuid.UUID) ([]publicModels.Cars, error) {
	internalCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()
	rows, err := conn.Query(internalCtx, sqlselectMyFavoriteCars, userID)
	if err != nil {
		return nil, fmt.Errorf("postgresql: %w", err)
	}
	defer rows.Close()

	var res []publicModels.Cars
	for rows.Next() {
		var p publicModels.Cars
		err = rows.Scan(
			&p.CarID,
			&p.Mark,
			&p.Model,
			&p.Kilometre,
			&p.Price,
			&p.Images,
		)
		if err != nil {
			return nil, fmt.Errorf("postgresql: %w", err)
		}
		res = append(res, p)
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("while processing results row: %w", rows.Err())
	}
	return res, nil
}
func selectMyCars(ctx context.Context, conn *pgxpool.Pool, userID uuid.UUID) ([]publicModels.Cars, error) {
	internalCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()
	rows, err := conn.Query(internalCtx, sqlSelectMyCars, userID)
	if err != nil {
		return nil, fmt.Errorf("postgresql: %w", err)
	}
	defer rows.Close()

	var res []publicModels.Cars
	for rows.Next() {
		var p publicModels.Cars
		err = rows.Scan(
			&p.CarID,
			&p.Mark,
			&p.Model,
			&p.Kilometre,
			&p.Price,
			&p.Images,
		)
		if err != nil {
			return nil, fmt.Errorf("postgresql: %w", err)
		}
		res = append(res, p)
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("while processing results row: %w", rows.Err())
	}
	return res, nil
}
func selectCarInfo(ctx context.Context, conn *pgxpool.Pool, userID, carID uuid.UUID) (publicModels.CarInfo, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()
	var car publicModels.CarInfo
	err := conn.QueryRow(ctx, sqlSelectCarInfo, carID, userID).Scan(
		&car.CarID,
		&car.Mark,
		&car.Model,
		&car.BuildYear,
		&car.Power,
		&car.TypePower,
		&car.Owners,
		&car.Condition,
		&car.SteeringWheel,
		&car.Color,
		&car.Descriptions,
		&car.CreatedAt,
		&car.UpdatedAt,
		&car.Release,
		&car.Images,
		&car.VIN,
		&car.Kilometre,
		&car.Price,
		&car.SellerID,
		&car.Status,
		&car.IsUserCar,
		&car.IsFavorite,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return publicModels.CarInfo{}, ErrCarNotFound
		}
		return publicModels.CarInfo{}, fmt.Errorf("select car info: postgresql: %w", err)
	}
	return car, nil
}

var ErrDuplicateVIN = errors.New("duplicate VIN")

func carWriteError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "car_vin_key" {
		return ErrDuplicateVIN
	}
	return err
}

func insertAutoCard(ctx context.Context, conn *pgxpool.Pool, userID uuid.UUID, params publicModels.CarInfo, images []string) (uuid.UUID, error) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	tx, err := conn.Begin(ctx)
	if err != nil {
		return uuid.Nil, fmt.Errorf("could not start transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	var carID uuid.UUID
	err = tx.QueryRow(
		ctx,
		sqlInsertAutoCard,
		userID,
		uuid.New(),
		params.Mark,
		params.Model,
		params.BuildYear,
		params.Power,
		params.TypePower,
		params.Owners,
		params.Condition,
		params.SteeringWheel,
		params.Color,
		params.Descriptions,
		params.CreatedAt,
		params.UpdatedAt,
		params.Release,
		images,
		params.VIN,
		params.Kilometre,
		params.Price,
	).Scan(&carID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert car: postgresql: %w", carWriteError(err))
	}
	if err = tx.Commit(ctx); err != nil {
		return uuid.Nil, fmt.Errorf("commit car insert: %w", err)
	}
	return carID, nil
}

func updateAutoInfo(ctx context.Context, conn *pgxpool.Pool, userID uuid.UUID, carID uuid.UUID, params publicModels.UpdateCarInfo) error {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("could not start transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	// Lock the owned car before changing it or creating its missing price row.
	var ownedCarID uuid.UUID
	err = tx.QueryRow(ctx, `
		SELECT c.id
		FROM cars.car AS c
		WHERE c.id = $1 AND EXISTS (
			SELECT 1 FROM cars.user_cars WHERE car_id = c.id AND user_id = $2
		)
		FOR UPDATE OF c
	`, carID, userID).Scan(&ownedCarID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrCarNotFound
	}
	if err != nil {
		return fmt.Errorf("lock car for update: %w", err)
	}
	if params == (publicModels.UpdateCarInfo{}) {
		return nil
	}

	_, err = tx.Exec(ctx, sqlUpdateAutoInfo,
		ownedCarID,
		params.Mark,
		params.Model,
		params.BuildYear,
		params.Power,
		params.TypePower,
		params.Owners,
		params.Condition,
		params.SteeringWheel,
		params.Color,
		params.Descriptions,
		params.Release,
		params.Images,
		params.VIN,
		params.Kilometre,
	)
	if err != nil {
		return fmt.Errorf("update car: %w", carWriteError(err))
	}
	if params.Price != nil {
		if _, err := tx.Exec(ctx, sqlUpdateAutoPrice, ownedCarID, params.Price); err != nil {
			return fmt.Errorf("update car price: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit car update: %w", err)

	}
	return nil
}
func selectAllCarCards(ctx context.Context, t pgx.Tx) (cars []publicModels.CarInfo, err error) {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	rows, err := t.Query(ctx, sqlselectAllCarCards)
	if err != nil {
		return nil, fmt.Errorf("postgresql: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var car publicModels.CarInfo
		err = rows.Scan(
			&car.CarID,
			&car.Mark,
			&car.Model,
			&car.BuildYear,
			&car.Power,
			&car.TypePower,
			&car.Owners,
			&car.Condition,
			&car.SteeringWheel,
			&car.Color,
			&car.Descriptions,
			&car.CreatedAt,
			&car.UpdatedAt,
			&car.Release,
			&car.Images,
			&car.VIN,
			&car.Kilometre,
			&car.Price,
			&car.SellerID,
			&car.Status,
		)
		if err != nil {
			return nil, fmt.Errorf("postgresql: %w", err)
		}
		cars = append(cars, car)
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("while processing results row: %w", rows.Err())
	}

	return cars, nil
}
func updateCardStatus(ctx context.Context, conn *pgxpool.Pool, carID uuid.UUID, status publicModels.CardStatus) error {
	ctx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("could not start transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()
	_, err = tx.Exec(
		ctx,
		sqlupdateStatusAutoCard,
		carID,
		status,
	)
	if err != nil {
		return fmt.Errorf("update car status: %w", err)
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit car status: %w", err)
	}
	return nil
}
