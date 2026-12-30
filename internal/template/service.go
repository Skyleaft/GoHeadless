package template

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"strings"
	"time"

	"GoHeadless/internal/auth"
	"GoHeadless/internal/domain"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	ExportZip(ctx context.Context, opts ExportOptions) ([]byte, string, error)
	ExportAIContext(ctx context.Context, opts ExportOptions) (string, string, error)
	ImportZip(ctx context.Context, reader io.ReaderAt, size int64, opts ImportOptions) (ImportResult, error)
	ListPresets() []PresetSummary
	ExportPresetZip(id string) ([]byte, string, error)
	ExportPresetAIContext(id string) (string, string, error)
	InstallPreset(ctx context.Context, id string, opts ImportOptions) (ImportResult, error)
}

type service struct {
	collRepo   domain.CollectionRepository
	recordRepo domain.RecordRepository
	authRepo   auth.Repository
}

func NewService(collRepo domain.CollectionRepository, recordRepo domain.RecordRepository, authRepo auth.Repository) Service {
	return &service{
		collRepo:   collRepo,
		recordRepo: recordRepo,
		authRepo:   authRepo,
	}
}

func (s *service) buildExportPackage(ctx context.Context, opts ExportOptions) (templatePackage, string, error) {
	all, err := s.collRepo.FindAll(ctx)
	if err != nil {
		return templatePackage{}, "", err
	}

	slugFilter := make(map[string]bool, len(opts.Slugs))
	for _, sl := range opts.Slugs {
		trimmed := strings.TrimSpace(sl)
		if trimmed != "" {
			slugFilter[trimmed] = true
		}
	}

	var selected []domain.Collection
	for _, c := range all {
		if len(slugFilter) == 0 || slugFilter[c.Slug] {
			selected = append(selected, c)
		}
	}
	if len(selected) == 0 {
		return templatePackage{}, "", fmt.Errorf("no matching collections found to export")
	}

	recordsMap := make(map[string][]domain.Record)
	if opts.IncludeRecords {
		for _, c := range selected {
			recs, err := s.recordRepo.FindAll(ctx, c.Slug)
			if err != nil {
				return templatePackage{}, "", err
			}
			clean := make([]domain.Record, 0, len(recs))
			for _, r := range recs {
				copyRec := make(domain.Record, len(r))
				for k, v := range r {
					if k == "_id" || k == "id" {
						continue
					}
					copyRec[k] = v
				}
				clean = append(clean, copyRec)
			}
			recordsMap[c.Slug] = clean
		}
	}

	name := strings.TrimSpace(opts.Name)
	if name == "" {
		if len(selected) == 1 {
			name = selected[0].Name + " Template"
		} else {
			name = "GoHeadless Collection Template"
		}
	}

	var roles []RoleTemplate
	roleNameByID := make(map[string]string)
	if (opts.IncludeRoles || opts.IncludeUsers) && s.authRepo != nil {
		allRoles, err := s.authRepo.GetAllRoles(ctx)
		if err != nil {
			return templatePackage{}, "", err
		}
		for _, r := range allRoles {
			roleNameByID[r.ID.Hex()] = r.Name
			if opts.IncludeRoles {
				roles = append(roles, RoleTemplate{
					Name:        r.Name,
					Description: r.Description,
					Permissions: r.Permissions,
				})
			}
		}
	}

	var users []UserTemplate
	if opts.IncludeUsers && s.authRepo != nil {
		allUsers, err := s.authRepo.GetAllUsers(ctx)
		if err != nil {
			return templatePackage{}, "", err
		}
		for _, u := range allUsers {
			if u.IsInitialAdmin {
				continue // Never export initial superadmin account
			}
			var roleNames []string
			for _, rid := range u.EffectiveRoleIDs() {
				if rn := roleNameByID[rid]; rn != "" {
					roleNames = append(roleNames, rn)
				}
			}
			primaryRole := ""
			if len(roleNames) > 0 {
				primaryRole = roleNames[0]
			}
			users = append(users, UserTemplate{
				Username:     u.Username,
				Email:        u.Email,
				AvatarURL:    u.AvatarURL,
				RoleName:     primaryRole,
				RoleNames:    roleNames,
				ActiveStatus: u.ActiveStatus,
			})
		}
	}

	pkg := templatePackage{
		Manifest: Manifest{
			Name:        name,
			Description: strings.TrimSpace(opts.Description),
			Version:     "1.0.0",
			Group:       strings.TrimSpace(opts.Group),
			ExportedAt:  time.Now().UTC(),
			RoleCount:   len(roles),
			UserCount:   len(users),
		},
		Collections: selected,
		Records:     recordsMap,
		Roles:       roles,
		Users:       users,
	}
	return pkg, sanitizeFilename(name), nil
}

func (s *service) ExportZip(ctx context.Context, opts ExportOptions) ([]byte, string, error) {
	pkg, baseName, err := s.buildExportPackage(ctx, opts)
	if err != nil {
		return nil, "", err
	}
	data, err := packZip(pkg)
	if err != nil {
		return nil, "", err
	}
	return data, baseName + ".zip", nil
}

func (s *service) ExportAIContext(ctx context.Context, opts ExportOptions) (string, string, error) {
	pkg, baseName, err := s.buildExportPackage(ctx, opts)
	if err != nil {
		return "", "", err
	}
	return GenerateAIContext(pkg), baseName + "-ai-context.md", nil
}

func (s *service) ImportZip(ctx context.Context, reader io.ReaderAt, size int64, opts ImportOptions) (ImportResult, error) {
	zr, err := zip.NewReader(reader, size)
	if err != nil {
		return ImportResult{}, fmt.Errorf("invalid zip archive: %w", err)
	}

	pkg, err := unpackZip(zr)
	if err != nil {
		return ImportResult{}, err
	}
	return s.applyPackage(ctx, pkg, opts)
}

func (s *service) ListPresets() []PresetSummary {
	presets := buildPresets()
	order := []string{"article-app", "product-catalog"}
	out := make([]PresetSummary, 0, len(presets))
	for _, id := range order {
		pkg, ok := presets[id]
		if !ok {
			continue
		}
		slugs := make([]string, 0, len(pkg.Collections))
		for _, c := range pkg.Collections {
			slugs = append(slugs, c.Slug)
		}
		recCount := 0
		for _, recs := range pkg.Records {
			recCount += len(recs)
		}
		out = append(out, PresetSummary{
			ID:          id,
			Name:        pkg.Manifest.Name,
			Description: pkg.Manifest.Description,
			Group:       pkg.Manifest.Group,
			Collections: slugs,
			RecordCount: recCount,
			RoleCount:   len(pkg.Roles),
			UserCount:   len(pkg.Users),
		})
	}
	return out
}

func (s *service) ExportPresetZip(id string) ([]byte, string, error) {
	presets := buildPresets()
	pkg, ok := presets[id]
	if !ok {
		return nil, "", fmt.Errorf("template preset %q not found", id)
	}
	data, err := packZip(pkg)
	if err != nil {
		return nil, "", err
	}
	return data, sanitizeFilename(id) + "-template.zip", nil
}

func (s *service) ExportPresetAIContext(id string) (string, string, error) {
	presets := buildPresets()
	pkg, ok := presets[id]
	if !ok {
		return "", "", fmt.Errorf("template preset %q not found", id)
	}
	return GenerateAIContext(pkg), sanitizeFilename(id) + "-ai-context.md", nil
}

func (s *service) InstallPreset(ctx context.Context, id string, opts ImportOptions) (ImportResult, error) {
	presets := buildPresets()
	pkg, ok := presets[id]
	if !ok {
		return ImportResult{}, fmt.Errorf("template preset %q not found", id)
	}
	return s.applyPackage(ctx, pkg, opts)
}

func (s *service) applyPackage(ctx context.Context, pkg templatePackage, opts ImportOptions) (ImportResult, error) {
	if opts.Mode == "" {
		opts.Mode = ImportModeSkip
	}
	groupOverride := strings.TrimSpace(opts.GroupOverride)
	res := ImportResult{
		TemplateName: pkg.Manifest.Name,
		Group:        groupOverride,
		Created:      []string{},
		Updated:      []string{},
		Skipped:      []string{},
		RolesCreated: []string{},
		RolesUpdated: []string{},
		RolesSkipped: []string{},
		UsersCreated: []string{},
		UsersSkipped: []string{},
	}
	if res.Group == "" {
		res.Group = pkg.Manifest.Group
	}

	for _, c := range pkg.Collections {
		if strings.TrimSpace(c.Slug) == "" {
			res.Errors = append(res.Errors, "skipped collection with empty slug")
			continue
		}
		c.ID = primitive.NilObjectID
		if groupOverride != "" {
			c.Group = groupOverride
		} else if c.Group == "" && pkg.Manifest.Group != "" {
			c.Group = pkg.Manifest.Group
		}

		existing, err := s.collRepo.FindBySlug(ctx, c.Slug)
		if err == nil && existing != nil {
			if opts.Mode == ImportModeOverwrite {
				c.ID = existing.ID
				if err := s.collRepo.Update(ctx, &c); err != nil {
					res.Errors = append(res.Errors, fmt.Sprintf("update %s: %v", c.Slug, err))
					continue
				}
				res.Updated = append(res.Updated, c.Slug)
			} else {
				res.Skipped = append(res.Skipped, c.Slug)
			}
		} else {
			if err := s.collRepo.Create(ctx, &c); err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("create %s: %v", c.Slug, err))
				continue
			}
			res.Created = append(res.Created, c.Slug)
		}

		if opts.IncludeRecords {
			if recs, ok := pkg.Records[c.Slug]; ok && len(recs) > 0 {
				for _, r := range recs {
					clean := make(domain.Record, len(r))
					for k, v := range r {
						if k == "_id" || k == "id" {
							continue
						}
						clean[k] = v
					}
					if _, err := s.recordRepo.Create(ctx, c.Slug, clean); err != nil {
						res.Errors = append(res.Errors, fmt.Sprintf("record in %s: %v", c.Slug, err))
						continue
					}
					res.RecordsImported++
				}
			}
		}
	}

	_ = s.collRepo.EnsurePhysicalCollections(ctx)

	// Import Roles
	if opts.IncludeRoles && len(pkg.Roles) > 0 && s.authRepo != nil {
		for _, rt := range pkg.Roles {
			roleName := strings.TrimSpace(rt.Name)
			if roleName == "" {
				continue
			}
			existing, err := s.authRepo.GetRoleByName(ctx, roleName)
			if err == nil && existing != nil {
				if opts.Mode == ImportModeOverwrite {
					existing.Description = rt.Description
					existing.Permissions = rt.Permissions
					if err := s.authRepo.UpdateRole(ctx, existing); err != nil {
						res.Errors = append(res.Errors, fmt.Sprintf("update role %s: %v", roleName, err))
						continue
					}
					res.RolesUpdated = append(res.RolesUpdated, roleName)
				} else {
					res.RolesSkipped = append(res.RolesSkipped, roleName)
				}
			} else {
				newRole := &domain.Role{
					Name:        roleName,
					Description: rt.Description,
					Permissions: rt.Permissions,
				}
				if newRole.Permissions == nil {
					newRole.Permissions = []domain.Permission{}
				}
				if err := s.authRepo.CreateRole(ctx, newRole); err != nil {
					res.Errors = append(res.Errors, fmt.Sprintf("create role %s: %v", roleName, err))
					continue
				}
				res.RolesCreated = append(res.RolesCreated, roleName)
			}
		}
	}

	// Import Users
	if opts.IncludeUsers && len(pkg.Users) > 0 && s.authRepo != nil {
		for _, ut := range pkg.Users {
			username := strings.TrimSpace(ut.Username)
			if username == "" {
				continue
			}
			existing, err := s.authRepo.GetUserByUsername(ctx, username)
			if err == nil && existing != nil {
				res.UsersSkipped = append(res.UsersSkipped, username)
				continue
			}

			// Collect deduplicated role names (supports both role_names[] and legacy role_name)
			seenRoles := make(map[string]bool)
			var roleNames []string
			for _, rn := range ut.RoleNames {
				t := strings.TrimSpace(rn)
				if t != "" && !seenRoles[t] {
					seenRoles[t] = true
					roleNames = append(roleNames, t)
				}
			}
			if t := strings.TrimSpace(ut.RoleName); t != "" && !seenRoles[t] {
				seenRoles[t] = true
				roleNames = append(roleNames, t)
			}
			if len(roleNames) == 0 {
				res.Errors = append(res.Errors, fmt.Sprintf("user %s: at least one role_name or role_names entry is required", username))
				continue
			}

			var roleIDs []string
			missingRole := false
			for _, rn := range roleNames {
				role, err := s.authRepo.GetRoleByName(ctx, rn)
				if err != nil || role == nil {
					res.Errors = append(res.Errors, fmt.Sprintf("user %s: role %q not found", username, rn))
					missingRole = true
					break
				}
				roleIDs = append(roleIDs, role.ID.Hex())
			}
			if missingRole || len(roleIDs) == 0 {
				continue
			}

			rawPass := ut.Password
			if rawPass == "" {
				rawPass = "ChangeMe123!"
			}
			hash, err := bcrypt.GenerateFromPassword([]byte(rawPass), bcrypt.DefaultCost)
			if err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("user %s: failed to hash password", username))
				continue
			}

			newUser := &domain.User{
				Username:       username,
				Email:          strings.TrimSpace(ut.Email),
				AvatarURL:      strings.TrimSpace(ut.AvatarURL),
				PasswordHash:   string(hash),
				RoleID:         roleIDs[0],
				RoleIDs:        roleIDs,
				IsInitialAdmin: false, // Never grant initial superadmin via template
				ActiveStatus:   ut.ActiveStatus,
			}
			if err := s.authRepo.CreateUser(ctx, newUser); err != nil {
				res.Errors = append(res.Errors, fmt.Sprintf("create user %s: %v", username, err))
				continue
			}
			res.UsersCreated = append(res.UsersCreated, username)
		}
	}

	return res, nil
}

func packZip(pkg templatePackage) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	manifest := pkg.Manifest
	manifest.Collections = make([]ManifestCollection, 0, len(pkg.Collections))
	for _, c := range pkg.Collections {
		recCount := len(pkg.Records[c.Slug])
		manifest.Collections = append(manifest.Collections, ManifestCollection{
			Slug:        c.Slug,
			Name:        c.Name,
			Group:       c.Group,
			RecordCount: recCount,
		})
	}

	manifest.RoleCount = len(pkg.Roles)
	manifest.UserCount = len(pkg.Users)

	if err := writeZipJSON(zw, "manifest.json", manifest); err != nil {
		return nil, err
	}

	if w, err := zw.Create("AI_CONTEXT.md"); err != nil {
		return nil, err
	} else if _, err := w.Write([]byte(GenerateAIContext(pkg))); err != nil {
		return nil, err
	}

	for _, c := range pkg.Collections {
		c.ID = primitive.NilObjectID
		if err := writeZipJSON(zw, path.Join("collections", c.Slug+".json"), c); err != nil {
			return nil, err
		}
		if recs, ok := pkg.Records[c.Slug]; ok && len(recs) > 0 {
			if err := writeZipJSON(zw, path.Join("records", c.Slug+".json"), recs); err != nil {
				return nil, err
			}
		}
	}

	if len(pkg.Roles) > 0 {
		if err := writeZipJSON(zw, "roles.json", pkg.Roles); err != nil {
			return nil, err
		}
	}
	if len(pkg.Users) > 0 {
		if err := writeZipJSON(zw, "users.json", pkg.Users); err != nil {
			return nil, err
		}
	}

	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func unpackZip(zr *zip.Reader) (templatePackage, error) {
	pkg := templatePackage{
		Records: make(map[string][]domain.Record),
	}

	for _, f := range zr.File {
		name := path.Clean(strings.ReplaceAll(f.Name, "\\", "/"))
		if f.FileInfo().IsDir() || strings.HasPrefix(name, "..") || path.IsAbs(name) {
			continue
		}

		rc, err := f.Open()
		if err != nil {
			return pkg, err
		}
		data, err := io.ReadAll(io.LimitReader(rc, 25<<20)) // 25 MB safety limit per file
		rc.Close()
		if err != nil {
			return pkg, err
		}

		switch {
		case name == "manifest.json":
			if err := json.Unmarshal(data, &pkg.Manifest); err != nil {
				return pkg, fmt.Errorf("invalid manifest.json: %w", err)
			}
		case strings.HasPrefix(name, "collections/") && strings.HasSuffix(name, ".json"):
			var coll domain.Collection
			if err := json.Unmarshal(data, &coll); err != nil {
				return pkg, fmt.Errorf("invalid collection file %s: %w", name, err)
			}
			pkg.Collections = append(pkg.Collections, coll)
		case strings.HasPrefix(name, "records/") && strings.HasSuffix(name, ".json"):
			slug := strings.TrimSuffix(path.Base(name), ".json")
			var recs []domain.Record
			if err := json.Unmarshal(data, &recs); err != nil {
				return pkg, fmt.Errorf("invalid records file %s: %w", name, err)
			}
			pkg.Records[slug] = recs
		case name == "roles.json":
			if err := json.Unmarshal(data, &pkg.Roles); err != nil {
				return pkg, fmt.Errorf("invalid roles.json: %w", err)
			}
		case name == "users.json":
			if err := json.Unmarshal(data, &pkg.Users); err != nil {
				return pkg, fmt.Errorf("invalid users.json: %w", err)
			}
		}
	}

	if len(pkg.Collections) == 0 && len(pkg.Roles) == 0 && len(pkg.Users) == 0 {
		return pkg, fmt.Errorf("no collections, roles, or users found in zip template")
	}
	if pkg.Manifest.Name == "" {
		pkg.Manifest.Name = "Imported Template"
	}
	return pkg, nil
}

func writeZipJSON(zw *zip.Writer, name string, v interface{}) error {
	w, err := zw.Create(name)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func sanitizeFilename(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		return "template"
	}
	return out
}
