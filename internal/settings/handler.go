package settings

import (
	"GoHeadless/internal/apierr"
	"GoHeadless/internal/domain"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) PublicRoutes(router fiber.Router) {
	router.Get("/settings/public", h.GetPublic)
}

func (h *Handler) AdminRoutes(router fiber.Router) {
	group := router.Group("/settings")
	group.Get("/", h.Get)
	group.Put("/", h.Update)
	group.Post("/reset", h.Reset)
}

func (h *Handler) GetPublic(c fiber.Ctx) error {
	pub, err := h.service.GetPublic(c.Context())
	if err != nil {
		return apierr.Internal("failed to load public settings", err)
	}
	return c.JSON(pub)
}

func (h *Handler) Get(c fiber.Ctx) error {
	s, err := h.service.Get(c.Context())
	if err != nil {
		return apierr.Internal("failed to load settings", err)
	}
	return c.JSON(s)
}

func (h *Handler) Update(c fiber.Ctx) error {
	var body domain.SystemSettings
	if err := c.Bind().JSON(&body); err != nil {
		return apierr.BadRequest("invalid JSON payload")
	}
	updated, err := h.service.Update(c.Context(), body)
	if err != nil {
		return apierr.BadRequest(err.Error())
	}
	return c.JSON(updated)
}

func (h *Handler) Reset(c fiber.Ctx) error {
	def, err := h.service.Reset(c.Context())
	if err != nil {
		return apierr.Internal("failed to reset settings", err)
	}
	return c.JSON(def)
}
