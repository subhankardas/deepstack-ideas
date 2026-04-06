package domain

import (
	"time"

	"github.com/uptrace/bun"
)

type MenuItem struct {
	bun.BaseModel `bun:"table:menu_items,alias:mi"`

	ID          string    `json:"id" bun:"id,pk,type:uuid,default:uuid_generate_v4()"`
	Name        string    `json:"name" bun:",notnull"`
	Description string    `json:"description"`
	Price       float64   `json:"price" bun:",notnull"`
	IsAvailable bool      `json:"is_available" bun:",notnull"`
	Category    string    `json:"category"`
	CreatedAt   time.Time `json:"created_at" bun:",notnull"`
	UpdatedAt   time.Time `json:"updated_at" bun:",notnull"`
}

type MenuService interface {
	CreateMenuItem(item *MenuItem) error
	GetMenuItem(id string) (*MenuItem, error)
	UpdateMenuItem(item *MenuItem) error
	DeleteMenuItem(id string) error
	ListMenuItems() ([]*MenuItem, error)
}

type MenuRepository interface {
	CreateMenuItem(item *MenuItem) error
	GetMenuItem(id string) (*MenuItem, error)
	UpdateMenuItem(item *MenuItem) error
	DeleteMenuItem(id string) error
	ListMenuItems() ([]*MenuItem, error)
}
