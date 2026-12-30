package settings

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"GoHeadless/internal/domain"
)

var hexColorRegex = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type Service interface {
	Get(ctx context.Context) (domain.SystemSettings, error)
	GetPublic(ctx context.Context) (domain.PublicSystemSettings, error)
	Update(ctx context.Context, input domain.SystemSettings) (domain.SystemSettings, error)
	Reset(ctx context.Context) (domain.SystemSettings, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Get(ctx context.Context) (domain.SystemSettings, error) {
	existing, err := s.repo.Get(ctx)
	if err != nil {
		return domain.SystemSettings{}, err
	}
	if existing == nil {
		return domain.DefaultSystemSettings(), nil
	}
	return mergeWithDefaults(*existing), nil
}

func (s *service) GetPublic(ctx context.Context) (domain.PublicSystemSettings, error) {
	full, err := s.Get(ctx)
	if err != nil {
		return domain.PublicSystemSettings{}, err
	}
	return domain.PublicSystemSettings{
		Site:               full.Site,
		Theme:              full.Theme,
		EnableAPIDocs:      full.API.EnableAPIDocs,
		MaintenanceMode:    full.API.MaintenanceMode,
		MaintenanceMessage: full.API.MaintenanceMessage,
	}, nil
}

func (s *service) Update(ctx context.Context, input domain.SystemSettings) (domain.SystemSettings, error) {
	cleaned := mergeWithDefaults(input)

	// Normalize strings
	cleaned.Site.SiteName = strings.TrimSpace(cleaned.Site.SiteName)
	if cleaned.Site.SiteName == "" {
		return domain.SystemSettings{}, fmt.Errorf("site name is required")
	}
	cleaned.Site.Tagline = strings.TrimSpace(cleaned.Site.Tagline)
	cleaned.Site.SiteURL = strings.TrimSpace(cleaned.Site.SiteURL)
	cleaned.Site.SupportEmail = strings.TrimSpace(cleaned.Site.SupportEmail)
	cleaned.Site.DefaultLocale = strings.TrimSpace(cleaned.Site.DefaultLocale)
	cleaned.Site.Timezone = strings.TrimSpace(cleaned.Site.Timezone)

	// Validate theme
	switch cleaned.Theme.DefaultMode {
	case "light", "dark", "system":
	default:
		return domain.SystemSettings{}, fmt.Errorf("invalid default theme mode: %s", cleaned.Theme.DefaultMode)
	}
	if !hexColorRegex.MatchString(cleaned.Theme.PrimaryColor) {
		return domain.SystemSettings{}, fmt.Errorf("primary color must be a valid 6-digit hex color")
	}
	switch cleaned.Theme.BorderRadius {
	case "sm", "md", "lg", "xl":
	default:
		return domain.SystemSettings{}, fmt.Errorf("invalid border radius: %s", cleaned.Theme.BorderRadius)
	}

	// Validate API settings
	if cleaned.API.DefaultPageSize < 1 || cleaned.API.DefaultPageSize > 200 {
		return domain.SystemSettings{}, fmt.Errorf("default page size must be between 1 and 200")
	}
	if cleaned.API.MaxPageSize < cleaned.API.DefaultPageSize || cleaned.API.MaxPageSize > 500 {
		return domain.SystemSettings{}, fmt.Errorf("max page size must be between default page size and 500")
	}

	// Validate Media settings
	if cleaned.Media.MaxUploadMB < 1 || cleaned.Media.MaxUploadMB > 500 {
		return domain.SystemSettings{}, fmt.Errorf("max upload size must be between 1 and 500 MB")
	}
	exts := make([]string, 0, len(cleaned.Media.AllowedExtensions))
	for _, ext := range cleaned.Media.AllowedExtensions {
		e := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(ext), "."))
		if e != "" {
			exts = append(exts, e)
		}
	}
	cleaned.Media.AllowedExtensions = exts

	// Validate Security settings
	if cleaned.Security.SessionTimeoutHours < 1 || cleaned.Security.SessionTimeoutHours > 720 {
		return domain.SystemSettings{}, fmt.Errorf("session timeout must be between 1 and 720 hours")
	}
	if cleaned.Security.MinPasswordLength < 6 || cleaned.Security.MinPasswordLength > 128 {
		return domain.SystemSettings{}, fmt.Errorf("minimum password length must be between 6 and 128")
	}

	cleaned.ID = defaultDocID
	cleaned.UpdatedAt = time.Now().UTC()

	if err := s.repo.Save(ctx, &cleaned); err != nil {
		return domain.SystemSettings{}, err
	}
	return cleaned, nil
}

func (s *service) Reset(ctx context.Context) (domain.SystemSettings, error) {
	def := domain.DefaultSystemSettings()
	if err := s.repo.Save(ctx, &def); err != nil {
		return domain.SystemSettings{}, err
	}
	return def, nil
}

func mergeWithDefaults(in domain.SystemSettings) domain.SystemSettings {
	def := domain.DefaultSystemSettings()
	if in.Site.SiteName == "" {
		in.Site.SiteName = def.Site.SiteName
	}
	if in.Site.DefaultLocale == "" {
		in.Site.DefaultLocale = def.Site.DefaultLocale
	}
	if in.Site.Timezone == "" {
		in.Site.Timezone = def.Site.Timezone
	}
	if in.Theme.DefaultMode == "" {
		in.Theme.DefaultMode = def.Theme.DefaultMode
	}
	if in.Theme.PrimaryColor == "" {
		in.Theme.PrimaryColor = def.Theme.PrimaryColor
	}
	if in.Theme.BorderRadius == "" {
		in.Theme.BorderRadius = def.Theme.BorderRadius
	}
	if in.API.DefaultPageSize == 0 {
		in.API.DefaultPageSize = def.API.DefaultPageSize
	}
	if in.API.MaxPageSize == 0 {
		in.API.MaxPageSize = def.API.MaxPageSize
	}
	if in.Media.MaxUploadMB == 0 {
		in.Media.MaxUploadMB = def.Media.MaxUploadMB
	}
	if in.Media.AllowedExtensions == nil {
		in.Media.AllowedExtensions = def.Media.AllowedExtensions
	}
	if in.Security.SessionTimeoutHours == 0 {
		in.Security.SessionTimeoutHours = def.Security.SessionTimeoutHours
	}
	if in.Security.MinPasswordLength == 0 {
		in.Security.MinPasswordLength = def.Security.MinPasswordLength
	}
	return in
}
