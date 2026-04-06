package service

import (
	"time"

	"github.com/subhankardas/deepstack-ideas/foodflix/internal/domain"
	"github.com/subhankardas/deepstack-ideas/foodflix/internal/event"
)

type menuService struct {
	repo      domain.MenuRepository
	publisher *event.MenuEventPublisher
}

func NewMenuService(repo domain.MenuRepository, publisher *event.MenuEventPublisher) domain.MenuService {
	return &menuService{
		repo:      repo,
		publisher: publisher,
	}
}

func (s *menuService) CreateMenuItem(item *domain.MenuItem) error {
	item.CreatedAt = time.Now().UTC()
	item.UpdatedAt = time.Now().UTC()

	if err := s.repo.CreateMenuItem(item); err != nil {
		return err
	}

	s.publisher.PublishMenuItemCreated(item)
	return nil
}

func (s *menuService) GetMenuItem(id string) (*domain.MenuItem, error) {
	return s.repo.GetMenuItem(id)
}

func (s *menuService) UpdateMenuItem(item *domain.MenuItem) error {
	// Fetch the existing item
	existing, err := s.repo.GetMenuItem(item.ID)
	if err != nil {
		return err
	}

	item.CreatedAt = existing.CreatedAt
	item.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdateMenuItem(item); err != nil {
		return err
	}

	s.publisher.PublishMenuItemUpdated(item)
	return nil
}

func (s *menuService) DeleteMenuItem(id string) error {
	if err := s.repo.DeleteMenuItem(id); err != nil {
		return err
	}

	s.publisher.PublishMenuItemDeleted(id)
	return nil
}

func (s *menuService) ListMenuItems() ([]*domain.MenuItem, error) {
	return s.repo.ListMenuItems()
}
