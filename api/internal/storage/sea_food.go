package storage

import (
	"context"
	"fmt"
	"oo-api/internal/domain"
	"oo-api/internal/storage/dto"

	sq "github.com/Masterminds/squirrel"
)

func (s Storage) CreateSeafoodItem(ctx context.Context, item domain.SeafoodItem) error {
	query, args, err := sq.Insert("products").
		Columns(
			"id",
			"name",
			"species",
			"origin_country",
			"production_method",
			"price_per_tonne",
			"supplier_name",
			"certification",
			"is_deleted",
		).
		Values(
			item.ID,
			item.Name,
			item.Species,
			item.OriginCountry,
			item.ProductionMethod,
			item.PricePerTonne,
			item.SupplierName,
			item.Certification,
			false,
		).
		Suffix("ON CONFLICT (id) DO NOTHING").
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		s.logger.WithContext(ctx).WithError(err).Error("Failed to build insert seafood item query")
		return fmt.Errorf("failed to build insert seafood item query: %w", err)
	}

	_, err = s.ext.ExecContext(ctx, query, args...)
	if err != nil {
		s.logger.WithContext(ctx).WithError(err).Error("Failed to insert seafood item")
		return fmt.Errorf("failed to insert seafood item: %w", err)
	}

	return nil
}

func (s Storage) GetSeafoodItems(ctx context.Context, filter domain.GetSeafoodItem) ([]domain.SeafoodItem, error) {
	q := sq.Select(`
		id AS id,
		name AS name,
		species AS species,
		origin_country AS origin_country,
		production_method AS production_method,
		price_per_tonne AS price_per_tonne,
		supplier_name AS supplier_name,
		certification AS certification,
		is_deleted AS is_deleted
	`).
		From("products").
		PlaceholderFormat(sq.Dollar)

	q = generateGetSeafoodItem(q, filter)

	toSQL, args, err := q.ToSql()
	if err != nil {
		s.logger.WithContext(ctx).WithError(err).Error("Failed to generate SQL query for GetSeafoodItems")
		return nil, fmt.Errorf("failed to build GetSeafoodItems query: %w", err)
	}

	rows, err := s.ext.QueryxContext(ctx, toSQL, args...)
	if err != nil {
		s.logger.WithContext(ctx).WithError(err).Error("Failed to execute GetSeafoodItems query")
		return nil, fmt.Errorf("failed to execute GetSeafoodItems query: %w", err)
	}
	defer rows.Close()

	var items dto.SeafoodItemsStorage
	for rows.Next() {
		var it dto.SeafoodItemStorage
		if err = rows.StructScan(&it); err != nil {
			s.logger.WithContext(ctx).WithError(err).Error("Failed to scan seafood item row")
			return nil, fmt.Errorf("failed to scan seafood item row: %w", err)
		}
		items = append(items, it)
	}

	if err := rows.Err(); err != nil {
		s.logger.WithContext(ctx).WithError(err).Error("Error iterating over seafood item rows")
		return nil, fmt.Errorf("rows iteration error: %w", err)
	}

	return items.ToDomain(), nil
}

// UpdateSeafoodItem
func (s Storage) UpdateSeafoodItem(ctx context.Context, upd domain.UpdateSeafoodItem) error {
	builder := sq.Update("products").
		Where(sq.Eq{"id": upd.ID})

	updateCount := 0

	if upd.Name != nil {
		builder = builder.Set("name", *upd.Name)
		updateCount++
	}
	if upd.Species != nil {
		builder = builder.Set("species", *upd.Species)
		updateCount++
	}
	if upd.OriginCountry != nil {
		builder = builder.Set("origin_country", *upd.OriginCountry)
		updateCount++
	}
	if upd.ProductionMethod != nil {
		builder = builder.Set("production_method", *upd.ProductionMethod)
		updateCount++
	}
	if upd.PricePerTonne != nil {
		builder = builder.Set("price_per_tonne", *upd.PricePerTonne)
		updateCount++
	}
	if upd.SupplierName != nil {
		builder = builder.Set("supplier_name", *upd.SupplierName)
		updateCount++
	}
	if upd.Certification != nil {
		builder = builder.Set("certification", *upd.Certification)
		updateCount++
	}

	if updateCount == 0 {
		return fmt.Errorf("no fields to update")
	}

	query, args, err := builder.PlaceholderFormat(sq.Dollar).ToSql()
	if err != nil {
		s.logger.WithContext(ctx).WithError(err).Error("Failed to build UpdateSeafoodItem query")
		return fmt.Errorf("failed to build UpdateSeafoodItem query: %w", err)
	}

	_, err = s.ext.ExecContext(ctx, query, args...)
	if err != nil {
		s.logger.WithContext(ctx).WithError(err).Error("Failed to execute UpdateSeafoodItem query")
		return fmt.Errorf("failed to execute UpdateSeafoodItem query: %w", err)
	}

	return nil
}

// DeleteSeafoodItem : soft delete (is_deleted=true)
func (s Storage) DeleteSeafoodItem(ctx context.Context, id string) error {
	query, args, err := sq.Update("products").
		Set("is_deleted", true).
		Where(sq.Eq{"id": string(id)}).
		PlaceholderFormat(sq.Dollar).
		ToSql()

	if err != nil {
		s.logger.WithContext(ctx).WithError(err).Error("Failed to build DeleteSeafoodItem query")
		return fmt.Errorf("failed to build DeleteSeafoodItem query: %w", err)
	}

	_, err = s.ext.ExecContext(ctx, query, args...)
	if err != nil {
		s.logger.WithContext(ctx).WithError(err).Error("Failed to execute DeleteSeafoodItem query")
		return fmt.Errorf("failed to execute DeleteSeafoodItem query: %w", err)
	}

	return nil
}

func (s Storage) SeafoodItemExists(ctx context.Context, id string) (bool, error) {
	q := sq.Select("COUNT(*)").
		From("products").
		Where(sq.Eq{"id": id}).
		PlaceholderFormat(sq.Dollar)

	toSQL, args, err := q.ToSql()
	if err != nil {
		s.logger.WithContext(ctx).WithError(err).Error("Failed to build SeafoodItemExists query")
		return false, fmt.Errorf("failed to build SeafoodItemExists query: %w", err)
	}

	var count int
	err = s.ext.QueryRowxContext(ctx, toSQL, args...).Scan(&count)
	if err != nil {
		s.logger.WithContext(ctx).WithError(err).Error("Failed to execute SeafoodItemExists query")
		return false, fmt.Errorf("failed to execute SeafoodItemExists query: %w", err)
	}

	return count > 0, nil
}

func generateGetSeafoodItem(q sq.SelectBuilder, f domain.GetSeafoodItem) sq.SelectBuilder {
	q = q.Where(sq.Eq{"is_deleted": false})

	if f.ID != nil {
		q = q.Where(sq.Eq{"id": f.ID})
	}

	switch {
	case f.MinPrice != nil && f.MaxPrice != nil:
		q = q.Where(sq.And{
			sq.GtOrEq{"price_per_tonne": *f.MinPrice},
			sq.LtOrEq{"price_per_tonne": *f.MaxPrice},
		})

	case f.MinPrice != nil:
		q = q.Where(sq.GtOrEq{"price_per_tonne": *f.MinPrice})

	case f.MaxPrice != nil:
		q = q.Where(sq.LtOrEq{"price_per_tonne": *f.MaxPrice})
	}

	return q
}
