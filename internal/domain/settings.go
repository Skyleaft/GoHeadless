package domain

import "time"

type SiteSettings struct {
	SiteName      string `bson:"site_name" json:"site_name"`
	Tagline       string `bson:"tagline" json:"tagline"`
	SiteURL       string `bson:"site_url" json:"site_url"`
	LogoURL       string `bson:"logo_url" json:"logo_url"`
	FaviconURL    string `bson:"favicon_url" json:"favicon_url"`
	FooterText    string `bson:"footer_text" json:"footer_text"`
	SupportEmail  string `bson:"support_email" json:"support_email"`
	DefaultLocale string `bson:"default_locale" json:"default_locale"`
	Timezone      string `bson:"timezone" json:"timezone"`
}

type ThemeSettings struct {
	DefaultMode             string `bson:"default_mode" json:"default_mode"` // light | dark | system
	PrimaryColor            string `bson:"primary_color" json:"primary_color"`
	BorderRadius            string `bson:"border_radius" json:"border_radius"` // sm | md | lg | xl
	SidebarDefaultCollapsed bool   `bson:"sidebar_default_collapsed" json:"sidebar_default_collapsed"`
	AllowUserThemeOverride  bool   `bson:"allow_user_theme_override" json:"allow_user_theme_override"`
}

type APISettings struct {
	DefaultPageSize    int    `bson:"default_page_size" json:"default_page_size"`
	MaxPageSize        int    `bson:"max_page_size" json:"max_page_size"`
	EnableAPIDocs      bool   `bson:"enable_api_docs" json:"enable_api_docs"`
	MaintenanceMode    bool   `bson:"maintenance_mode" json:"maintenance_mode"`
	MaintenanceMessage string `bson:"maintenance_message" json:"maintenance_message"`
}

type MediaSettings struct {
	MaxUploadMB       int      `bson:"max_upload_mb" json:"max_upload_mb"`
	AllowedExtensions []string `bson:"allowed_extensions" json:"allowed_extensions"`
}

type SecuritySettings struct {
	SessionTimeoutHours     int  `bson:"session_timeout_hours" json:"session_timeout_hours"`
	MinPasswordLength       int  `bson:"min_password_length" json:"min_password_length"`
	AllowPublicRegistration bool `bson:"allow_public_registration" json:"allow_public_registration"`
}

type SystemSettings struct {
	ID        string           `bson:"_id" json:"id"`
	Site      SiteSettings     `bson:"site" json:"site"`
	Theme     ThemeSettings    `bson:"theme" json:"theme"`
	API       APISettings      `bson:"api" json:"api"`
	Media     MediaSettings    `bson:"media" json:"media"`
	Security  SecuritySettings `bson:"security" json:"security"`
	UpdatedAt time.Time        `bson:"updated_at" json:"updated_at"`
}

type PublicSystemSettings struct {
	Site               SiteSettings  `json:"site"`
	Theme              ThemeSettings `json:"theme"`
	EnableAPIDocs      bool          `json:"enable_api_docs"`
	MaintenanceMode    bool          `json:"maintenance_mode"`
	MaintenanceMessage string        `json:"maintenance_message"`
}

func DefaultSystemSettings() SystemSettings {
	return SystemSettings{
		ID: "default",
		Site: SiteSettings{
			SiteName:      "GoHeadless",
			Tagline:       "Admin Console",
			SiteURL:       "",
			LogoURL:       "",
			FaviconURL:    "",
			FooterText:    "",
			SupportEmail:  "",
			DefaultLocale: "en",
			Timezone:      "UTC",
		},
		Theme: ThemeSettings{
			DefaultMode:             "system",
			PrimaryColor:            "#0d9488",
			BorderRadius:            "lg",
			SidebarDefaultCollapsed: false,
			AllowUserThemeOverride:  true,
		},
		API: APISettings{
			DefaultPageSize:    20,
			MaxPageSize:        100,
			EnableAPIDocs:      true,
			MaintenanceMode:    false,
			MaintenanceMessage: "The system is currently undergoing scheduled maintenance. Please check back soon.",
		},
		Media: MediaSettings{
			MaxUploadMB:       10,
			AllowedExtensions: []string{"jpg", "jpeg", "png", "webp", "gif", "svg", "pdf"},
		},
		Security: SecuritySettings{
			SessionTimeoutHours:     24,
			MinPasswordLength:       8,
			AllowPublicRegistration: false,
		},
		UpdatedAt: time.Now().UTC(),
	}
}
