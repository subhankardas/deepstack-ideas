package repository

import (
	"context"

	"github.com/subhankardas/deepstack-ideas/foodflix/internal/domain"
	"github.com/uptrace/bun"
)

type menuRepository struct {
	db *bun.DB
}

func NewMenuRepository(db *bun.DB) domain.MenuRepository {
	return &menuRepository{
		db: db,
	}
}

func (r *menuRepository) CreateMenuItem(item *domain.MenuItem) error {
	_, err := r.db.NewInsert().Model(item).Exec(context.Background())
	return err
}

func (r *menuRepository) GetMenuItem(id string) (*domain.MenuItem, error) {
	item := new(domain.MenuItem)
	err := r.db.NewSelect().Model(item).Where("id = ?", id).Scan(context.Background())
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (r *menuRepository) UpdateMenuItem(item *domain.MenuItem) error {
	_, err := r.db.NewUpdate().Model(item).
		Where("id = ?", item.ID).
		Exec(context.Background())
	return err
}

func (r *menuRepository) DeleteMenuItem(id string) error {
	_, err := r.db.NewDelete().Model((*domain.MenuItem)(nil)).Where("id = ?", id).Exec(context.Background())
	return err
}

func (r *menuRepository) ListMenuItems() ([]*domain.MenuItem, error) {
	var items []*domain.MenuItem
	err := r.db.NewSelect().Model(&items).Scan(context.Background())
	return items, err
}
