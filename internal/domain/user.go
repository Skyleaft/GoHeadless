package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User represents an administrator or user of the system
type User struct {
	ID                primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Username          string             `bson:"username" json:"username" validate:"required"`
	Email             string             `bson:"email,omitempty" json:"email,omitempty"`
	AvatarURL         string             `bson:"avatar_url,omitempty" json:"avatar_url,omitempty"`
	PasswordHash      string             `bson:"password_hash" json:"-"`
	RoleID            string             `bson:"role_id" json:"role_id"`
	RoleIDs           []string           `bson:"role_ids,omitempty" json:"role_ids,omitempty"`
	IsInitialAdmin    bool               `bson:"is_initial_admin" json:"is_initial_admin"`
	ActiveStatus      bool               `bson:"active_status" json:"active_status"`
	ResetTokenHash    string             `bson:"reset_token_hash,omitempty" json:"-"`
	ResetTokenExpires *time.Time         `bson:"reset_token_expires,omitempty" json:"-"`
}

// EffectiveRoleIDs returns deduplicated role IDs for the user, falling back to legacy RoleID.
func (u *User) EffectiveRoleIDs() []string {
	seen := make(map[string]bool)
	var out []string
	for _, id := range u.RoleIDs {
		if id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	if u.RoleID != "" && !seen[u.RoleID] {
		seen[u.RoleID] = true
		out = append(out, u.RoleID)
	}
	return out
}

// Role defines the access control scope for a user
type Role struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Name        string             `bson:"name" json:"name" validate:"required"`
	Description string             `bson:"description,omitempty" json:"description,omitempty"`
	// * means all collections, otherwise list of collection slugs
	Permissions []Permission `bson:"permissions" json:"permissions"`
}

type Permission struct {
	CollectionSlug string   `bson:"collection_slug" json:"collection_slug"`
	Actions        []string `bson:"actions" json:"actions"` // "create", "read", "update", "delete"
}
