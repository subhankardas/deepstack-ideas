package handler

import (
	"database/sql"
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v3"
	"github.com/subhankardas/deepstack-ideas/foodflix/internal/domain"
)

type MenuHandler struct {
	service domain.MenuService
	logger  *slog.Logger
}

func NewMenuHandler(service domain.MenuService, logger *slog.Logger) *MenuHandler {
	return &MenuHandler{
		service: service,
		logger:  logger,
	}
}

func (h *MenuHandler) CreateMenuItem(c fiber.Ctx) error {
	var item domain.MenuItem
	if err := c.Bind().JSON(&item); err != nil {
		h.logger.Error("Failed to bind new menu item", slog.String("error", err.Error()))
		return c.Status(fiber.StatusBadRequest).JSON(domain.NewErrorResponseWithMessage(domain.ErrCodeInvalidRequest, err.Error()))
	}

	if err := h.service.CreateMenuItem(&item); err != nil {
		h.logger.Error("Failed to create menu item", slog.String("error", err.Error()))
		return c.Status(fiber.StatusInternalServerError).JSON(domain.NewErrorResponse(domain.ErrCodeInternal))
	}

	h.logger.Info("Menu item created", slog.String("id", item.ID))
	return c.Status(fiber.StatusCreated).JSON(item)
}

func (h *MenuHandler) GetMenuItem(c fiber.Ctx) error {
	id := c.Params("id")

	item, err := h.service.GetMenuItem(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			h.logger.Warn("Menu item not found", slog.String("id", id))
			return c.Status(fiber.StatusNotFound).JSON(domain.NewErrorResponse(domain.ErrCodeNotFound))
		}
		h.logger.Error("Failed to get menu item", slog.String("id", id), slog.String("error", err.Error()))
		return c.Status(fiber.StatusInternalServerError).JSON(domain.NewErrorResponse(domain.ErrCodeInternal))
	}

	h.logger.Info("Menu item retrieved", slog.String("id", id))
	return c.JSON(item)
}

func (h *MenuHandler) UpdateMenuItem(c fiber.Ctx) error {
	id := c.Params("id")

	var item domain.MenuItem
	if err := c.Bind().JSON(&item); err != nil {
		h.logger.Error("Failed to bind menu item for update", slog.String("id", id), slog.String("error", err.Error()))
		return c.Status(fiber.StatusBadRequest).JSON(domain.NewErrorResponseWithMessage(domain.ErrCodeInvalidRequest, err.Error()))
	}
	item.ID = id

	if err := h.service.UpdateMenuItem(&item); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			h.logger.Warn("Menu item not found for update", slog.String("id", id))
			return c.Status(fiber.StatusNotFound).JSON(domain.NewErrorResponse(domain.ErrCodeNotFound))
		}
		h.logger.Error("Failed to update menu item", slog.String("id", id), slog.String("error", err.Error()))
		return c.Status(fiber.StatusInternalServerError).JSON(domain.NewErrorResponse(domain.ErrCodeInternal))
	}

	h.logger.Info("Menu item updated", slog.String("id", id))
	return c.JSON(item)
}

func (h *MenuHandler) DeleteMenuItem(c fiber.Ctx) error {
	id := c.Params("id")

	if err := h.service.DeleteMenuItem(id); err != nil {
		h.logger.Error("Failed to delete menu item", slog.String("id", id), slog.String("error", err.Error()))
		return c.Status(fiber.StatusInternalServerError).JSON(domain.NewErrorResponse(domain.ErrCodeInternal))
	}

	h.logger.Info("Menu item deleted", slog.String("id", id))
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *MenuHandler) ListMenuItems(c fiber.Ctx) error {
	items, err := h.service.ListMenuItems()
	if err != nil {
		h.logger.Error("Failed to list menu items", slog.String("error", err.Error()))
		return c.Status(fiber.StatusInternalServerError).JSON(domain.NewErrorResponse(domain.ErrCodeInternal))
	}

	h.logger.Info("All menu items retrieved")
	return c.JSON(items)
}
