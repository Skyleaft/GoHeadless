package template

import (
	"time"

	"GoHeadless/internal/domain"
)

type ManifestCollection struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Group       string `json:"group,omitempty"`
	RecordCount int    `json:"record_count"`
}

type Manifest struct {
	Name        string               `json:"name"`
	Description string               `json:"description,omitempty"`
	Version     string               `json:"version"`
	Group       string               `json:"group,omitempty"`
	ExportedAt  time.Time            `json:"exported_at"`
	Collections []ManifestCollection `json:"collections"`
	RoleCount   int                  `json:"role_count,omitempty"`
	UserCount   int                  `json:"user_count,omitempty"`
}

// RoleTemplate is the portable, ID-free representation of a role in roles.json.
type RoleTemplate struct {
	Name        string              `json:"name"`
	Description string              `json:"description,omitempty"`
	Permissions []domain.Permission `json:"permissions"`
}

// UserTemplate is the portable representation of a user in users.json.
// Password hashes are never exported; optional Password is hashed on import.
type UserTemplate struct {
	Username     string   `json:"username"`
	Email        string   `json:"email,omitempty"`
	AvatarURL    string   `json:"avatar_url,omitempty"`
	Password     string   `json:"password,omitempty"`
	RoleName     string   `json:"role_name,omitempty"`
	RoleNames    []string `json:"role_names,omitempty"`
	ActiveStatus bool     `json:"active_status"`
}

type ExportOptions struct {
	Slugs          []string
	IncludeRecords bool
	IncludeRoles   bool
	IncludeUsers   bool
	Name           string
	Description    string
	Group          string
}

type ImportMode string

const (
	ImportModeSkip      ImportMode = "skip"
	ImportModeOverwrite ImportMode = "overwrite"
)

type ImportOptions struct {
	Mode           ImportMode
	GroupOverride  string
	IncludeRecords bool
	IncludeRoles   bool
	IncludeUsers   bool
}

type ImportResult struct {
	TemplateName    string   `json:"template_name"`
	Group           string   `json:"group,omitempty"`
	Created         []string `json:"created"`
	Updated         []string `json:"updated"`
	Skipped         []string `json:"skipped"`
	RecordsImported int      `json:"records_imported"`
	RolesCreated    []string `json:"roles_created"`
	RolesUpdated    []string `json:"roles_updated"`
	RolesSkipped    []string `json:"roles_skipped"`
	UsersCreated    []string `json:"users_created"`
	UsersSkipped    []string `json:"users_skipped"`
	Errors          []string `json:"errors,omitempty"`
}

type PresetSummary struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Group       string   `json:"group"`
	Collections []string `json:"collections"`
	RecordCount int      `json:"record_count"`
	RoleCount   int      `json:"role_count"`
	UserCount   int      `json:"user_count"`
}

type templatePackage struct {
	Manifest    Manifest
	Collections []domain.Collection
	Records     map[string][]domain.Record
	Roles       []RoleTemplate
	Users       []UserTemplate
}
