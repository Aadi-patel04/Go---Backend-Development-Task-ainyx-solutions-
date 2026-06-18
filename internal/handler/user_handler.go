// internal/handler/user_handler.go

package handler

import (
	"errors"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"github.com/aditya/go-user-api/internal/logger"
	"github.com/aditya/go-user-api/internal/models"
	"github.com/aditya/go-user-api/internal/service"
)

var validate = validator.New()

type UserHandler struct {
	svc service.UserService
}

func NewUserHandler(svc service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// ── POST /users ───────────────────────────────────────────────────────────────
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req models.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: "invalid request body"})
	}
	if err := validate.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: err.Error()})
	}

	user, err := h.svc.CreateUser(c.Context(), req)
	if err != nil {
		logger.Log.Error("CreateUser failed", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{Error: "internal server error"})
	}

	logger.Log.Info("User created", zap.Int32("id", user.ID))
	return c.Status(fiber.StatusCreated).JSON(user)
}

// ── GET /users/:id ────────────────────────────────────────────────────────────
func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: "invalid id"})
	}

	user, err := h.svc.GetUser(c.Context(), int32(id))
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{Error: "user not found"})
		}
		logger.Log.Error("GetUser failed", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{Error: "internal server error"})
	}

	return c.Status(fiber.StatusOK).JSON(user)
}

// ── PUT /users/:id ────────────────────────────────────────────────────────────
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: "invalid id"})
	}

	var req models.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: "invalid request body"})
	}
	if err := validate.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: err.Error()})
	}

	user, err := h.svc.UpdateUser(c.Context(), int32(id), req)
	if err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{Error: "user not found"})
		}
		logger.Log.Error("UpdateUser failed", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{Error: "internal server error"})
	}

	logger.Log.Info("User updated", zap.Int("id", id))
	return c.Status(fiber.StatusOK).JSON(user)
}

// ── DELETE /users/:id ─────────────────────────────────────────────────────────
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{Error: "invalid id"})
	}

	if err := h.svc.DeleteUser(c.Context(), int32(id)); err != nil {
		if errors.Is(err, service.ErrNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(models.ErrorResponse{Error: "user not found"})
		}
		logger.Log.Error("DeleteUser failed", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{Error: "internal server error"})
	}

	logger.Log.Info("User deleted", zap.Int("id", id))
	return c.SendStatus(fiber.StatusNoContent)
}

// ── GET /users ────────────────────────────────────────────────────────────────
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	page  := int32(c.QueryInt("page", 1))
	limit := int32(c.QueryInt("limit", 10))
	offset := (page - 1) * limit

	users, err := h.svc.ListUsers(c.Context(), limit, offset)
	if err != nil {
		logger.Log.Error("ListUsers failed", zap.Error(err))
		return c.Status(fiber.StatusInternalServerError).JSON(models.ErrorResponse{Error: "internal server error"})
	}

	return c.Status(fiber.StatusOK).JSON(users)
}
