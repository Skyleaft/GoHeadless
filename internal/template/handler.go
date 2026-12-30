package template

import (
	"bytes"
	"io"
	"strings"

	"GoHeadless/internal/apierr"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) AdminRoutes(router fiber.Router) {
	group := router.Group("/templates")
	group.Get("/export", h.Export)
	group.Get("/ai-context", h.AIContext)
	group.Get("/ai-guide", h.AIGuide)
	group.Post("/import", h.Import)
	group.Get("/presets", h.ListPresets)
	group.Get("/presets/:id/download", h.DownloadPreset)
	group.Get("/presets/:id/ai-context", h.PresetAIContext)
	group.Post("/presets/:id/install", h.InstallPreset)
}

func (h *Handler) AIGuide(c fiber.Ctx) error {
	md := GenerateTemplateSchemaGuide()
	c.Set("Content-Type", "text/markdown; charset=utf-8")
	c.Set("Content-Disposition", `attachment; filename="goheadless-template-ai-guide.md"`)
	return c.SendString(md)
}

func (h *Handler) AIContext(c fiber.Ctx) error {
	slugsParam := strings.TrimSpace(c.Query("slugs"))
	var slugs []string
	if slugsParam != "" {
		slugs = strings.Split(slugsParam, ",")
	}
	includeRecords := c.Query("include_records", "true") != "false"
	includeRoles := c.Query("include_roles", "true") != "false"
	includeUsers := c.Query("include_users", "true") != "false"

	md, filename, err := h.service.ExportAIContext(c.Context(), ExportOptions{
		Slugs:          slugs,
		IncludeRecords: includeRecords,
		IncludeRoles:   includeRoles,
		IncludeUsers:   includeUsers,
		Name:           c.Query("name"),
		Description:    c.Query("description"),
		Group:          c.Query("group"),
	})
	if err != nil {
		return apierr.BadRequest(err.Error())
	}

	c.Set("Content-Type", "text/markdown; charset=utf-8")
	c.Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	return c.SendString(md)
}

func (h *Handler) PresetAIContext(c fiber.Ctx) error {
	id := c.Params("id")
	md, filename, err := h.service.ExportPresetAIContext(id)
	if err != nil {
		return apierr.NotFound(err.Error())
	}
	c.Set("Content-Type", "text/markdown; charset=utf-8")
	c.Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	return c.SendString(md)
}

func (h *Handler) Export(c fiber.Ctx) error {
	slugsParam := strings.TrimSpace(c.Query("slugs"))
	var slugs []string
	if slugsParam != "" {
		slugs = strings.Split(slugsParam, ",")
	}
	includeRecords := c.Query("include_records", "true") != "false"
	includeRoles := c.Query("include_roles", "true") != "false"
	includeUsers := c.Query("include_users", "true") != "false"

	data, filename, err := h.service.ExportZip(c.Context(), ExportOptions{
		Slugs:          slugs,
		IncludeRecords: includeRecords,
		IncludeRoles:   includeRoles,
		IncludeUsers:   includeUsers,
		Name:           c.Query("name"),
		Description:    c.Query("description"),
		Group:          c.Query("group"),
	})
	if err != nil {
		return apierr.BadRequest(err.Error())
	}

	c.Set("Content-Type", "application/zip")
	c.Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	return c.Send(data)
}

func (h *Handler) Import(c fiber.Ctx) error {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return apierr.BadRequest("zip file is required (form field: file)")
	}
	f, err := fileHeader.Open()
	if err != nil {
		return apierr.Internal("failed to open uploaded zip", err)
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, 50<<20)) // 50 MB max zip
	if err != nil {
		return apierr.Internal("failed to read uploaded zip", err)
	}

	mode := ImportMode(c.FormValue("mode", "skip"))
	if mode != ImportModeOverwrite {
		mode = ImportModeSkip
	}
	includeRecords := c.FormValue("include_records", "true") != "false"
	includeRoles := c.FormValue("include_roles", "true") != "false"
	includeUsers := c.FormValue("include_users", "true") != "false"

	result, err := h.service.ImportZip(c.Context(), bytes.NewReader(data), int64(len(data)), ImportOptions{
		Mode:           mode,
		GroupOverride:  c.FormValue("group_override"),
		IncludeRecords: includeRecords,
		IncludeRoles:   includeRoles,
		IncludeUsers:   includeUsers,
	})
	if err != nil {
		return apierr.BadRequest(err.Error())
	}
	return c.JSON(result)
}

func (h *Handler) ListPresets(c fiber.Ctx) error {
	return c.JSON(h.service.ListPresets())
}

func (h *Handler) DownloadPreset(c fiber.Ctx) error {
	id := c.Params("id")
	data, filename, err := h.service.ExportPresetZip(id)
	if err != nil {
		return apierr.NotFound(err.Error())
	}
	c.Set("Content-Type", "application/zip")
	c.Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	return c.Send(data)
}

func (h *Handler) InstallPreset(c fiber.Ctx) error {
	id := c.Params("id")
	var body struct {
		Mode           string `json:"mode"`
		GroupOverride  string `json:"group_override"`
		IncludeRecords *bool  `json:"include_records"`
		IncludeRoles   *bool  `json:"include_roles"`
		IncludeUsers   *bool  `json:"include_users"`
	}
	_ = c.Bind().JSON(&body)

	mode := ImportMode(body.Mode)
	if mode != ImportModeOverwrite {
		mode = ImportModeSkip
	}
	includeRecords := true
	if body.IncludeRecords != nil {
		includeRecords = *body.IncludeRecords
	}
	includeRoles := true
	if body.IncludeRoles != nil {
		includeRoles = *body.IncludeRoles
	}
	includeUsers := true
	if body.IncludeUsers != nil {
		includeUsers = *body.IncludeUsers
	}

	result, err := h.service.InstallPreset(c.Context(), id, ImportOptions{
		Mode:           mode,
		GroupOverride:  body.GroupOverride,
		IncludeRecords: includeRecords,
		IncludeRoles:   includeRoles,
		IncludeUsers:   includeUsers,
	})
	if err != nil {
		return apierr.BadRequest(err.Error())
	}
	return c.JSON(result)
}
