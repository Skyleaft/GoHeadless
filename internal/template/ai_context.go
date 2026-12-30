package template

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"

	"GoHeadless/internal/domain"
)

//go:embed template_guide.md
var templateGuideMD string

// GenerateTemplateSchemaGuide returns a self-contained Markdown specification
// that teaches an AI coding assistant how to generate a valid GoHeadless template.zip.
func GenerateTemplateSchemaGuide() string {
	return templateGuideMD
}

func GenerateAIContext(pkg templatePackage) string {
	var b strings.Builder

	name := pkg.Manifest.Name
	if name == "" {
		name = "GoHeadless Application"
	}

	fmt.Fprintf(&b, "# %s — AI Application Context\n\n", name)
	if pkg.Manifest.Description != "" {
		fmt.Fprintf(&b, "%s\n\n", pkg.Manifest.Description)
	}
	b.WriteString("Use this context file to generate a frontend, mobile app, or API client powered by **GoHeadless CMS**.\n\n")

	b.WriteString("## Metadata\n\n")
	fmt.Fprintf(&b, "- **Template**: %s\n", name)
	if pkg.Manifest.Group != "" {
		fmt.Fprintf(&b, "- **Group**: %s\n", pkg.Manifest.Group)
	}
	fmt.Fprintf(&b, "- **Collections**: %d\n", len(pkg.Collections))
	b.WriteString("- **Base API URL**: `/api/v1` (e.g. `http://localhost:3000/api/v1`)\n")
	b.WriteString("- **Auth**: Public collections allow anonymous `GET`. Protected endpoints require `Authorization: Bearer <token>`.\n")
	b.WriteString("- **Auth Endpoints**:\n")
	b.WriteString("  - `POST /api/v1/auth/login` — `{ username, password }` → `{ token, user }`\n")
	b.WriteString("  - `POST /api/v1/auth/forgot-password` — `{ identifier }` (username or email)\n")
	b.WriteString("  - `POST /api/v1/auth/reset-password` — `{ token, new_password }`\n")
	b.WriteString("  - `PUT  /api/v1/admin/users/{id}` — edit username, email, `avatar_url`, `active_status`, `role_ids[]`, optional `password`\n")
	b.WriteString("  - `POST /api/v1/admin/users/{id}/reset-link` — generate 24h one-time reset link\n\n")

	b.WriteString("## Query Parameters (List Endpoints)\n\n")
	b.WriteString("- `page` (int, default `1`) & `limit` (int, default `20`)\n")
	b.WriteString("- `search=<term>` — case-insensitive search across `searchable: true` fields\n")
	b.WriteString("- `sort=<field>` or `sort=-<field>` (descending)\n")
	b.WriteString("- `filter[<field>]=<value>` — exact match\n")
	b.WriteString("- `filter[<field>][contains]=<value>` — substring match\n")
	b.WriteString("- `filter[<field>][gt|gte|lt|lte|ne|in|nin]=<value>` — comparison operators\n\n")

	b.WriteString("## Collections\n\n")
	for _, c := range pkg.Collections {
		access := "Restricted (Auth required)"
		if c.Access != nil && c.Access.IsPublic {
			access = "Public (Anonymous GET allowed)"
		}
		fmt.Fprintf(&b, "### %s (`%s`)\n\n", c.Name, c.Slug)
		if c.Description != "" {
			fmt.Fprintf(&b, "%s\n\n", c.Description)
		}
		if c.Group != "" {
			fmt.Fprintf(&b, "- **Group**: `%s`\n", c.Group)
		}
		fmt.Fprintf(&b, "- **Access**: %s\n", access)
		fmt.Fprintf(&b, "- **Endpoints**:\n")
		fmt.Fprintf(&b, "  - `GET    /api/v1/content/%s`\n", c.Slug)
		fmt.Fprintf(&b, "  - `GET    /api/v1/content/%s/{id}`\n", c.Slug)
		fmt.Fprintf(&b, "  - `POST   /api/v1/content/%s`\n", c.Slug)
		fmt.Fprintf(&b, "  - `PUT    /api/v1/content/%s/{id}`\n", c.Slug)
		fmt.Fprintf(&b, "  - `DELETE /api/v1/content/%s/{id}`\n\n", c.Slug)

		b.WriteString("#### Fields\n\n")
		writeFieldsTable(&b, c.Fields, "")
		b.WriteString("\n")

		b.WriteString("#### TypeScript Interface\n\n")
		b.WriteString("```ts\n")
		writeTypeScriptInterface(&b, c)
		b.WriteString("```\n\n")

		b.WriteString("#### Sample Record JSON\n\n")
		b.WriteString("```json\n")
		var sample interface{}
		if recs, ok := pkg.Records[c.Slug]; ok && len(recs) > 0 {
			sample = recs[0]
		} else {
			sample = generateSampleRecord(c.Fields)
		}
		pretty, _ := json.MarshalIndent(sample, "", "  ")
		b.Write(pretty)
		b.WriteString("\n```\n\n")
	}

	if len(pkg.Roles) > 0 {
		b.WriteString("## Roles\n\n")
		b.WriteString("| Role | Description | Permissions |\n")
		b.WriteString("| --- | --- | --- |\n")
		for _, r := range pkg.Roles {
			perms := make([]string, 0, len(r.Permissions))
			for _, p := range r.Permissions {
				perms = append(perms, fmt.Sprintf("`%s`: %s", p.CollectionSlug, strings.Join(p.Actions, ", ")))
			}
			fmt.Fprintf(&b, "| **%s** | %s | %s |\n", r.Name, r.Description, strings.Join(perms, "; "))
		}
		b.WriteString("\n")
	}

	if len(pkg.Users) > 0 {
		b.WriteString("## Sample Users\n\n")
		b.WriteString("| Username | Email | Avatar | Roles | Active |\n")
		b.WriteString("| --- | --- | --- | --- | --- |\n")
		for _, u := range pkg.Users {
			rolesList := u.RoleNames
			if len(rolesList) == 0 && u.RoleName != "" {
				rolesList = []string{u.RoleName}
			}
			avatar := u.AvatarURL
			if avatar == "" {
				avatar = "—"
			}
			fmt.Fprintf(&b, "| `%s` | %s | %s | %s | %v |\n", u.Username, u.Email, avatar, strings.Join(rolesList, ", "), u.ActiveStatus)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Component Field Types Reference\n\n")
	b.WriteString("Every GoHeadless field type and its expected JSON value / recommended UI widget:\n\n")
	b.WriteString("| Field Type | JSON Type | Sample Value | Recommended UI |\n")
	b.WriteString("| --- | --- | --- | --- |\n")
	b.WriteString("| `text` | `string` | `\"Hello world\"` | Single-line text input |\n")
	b.WriteString("| `textarea` | `string` | `\"Multi-line summary\"` | Multi-line textarea |\n")
	b.WriteString("| `richtext` | `string` (HTML) | `\"<h2>Title</h2><p>Body</p>\"` | Rich text editor / sanitized HTML renderer |\n")
	b.WriteString("| `number` | `number` | `42.5` | Numeric input |\n")
	b.WriteString("| `email` | `string` | `\"user@example.com\"` | Email input |\n")
	b.WriteString("| `password` | `string` | `\"••••••••\"` | Password input (never display raw) |\n")
	b.WriteString("| `phone` | `string` | `\"+1 555-0100\"` | Telephone input |\n")
	b.WriteString("| `url` | `string` | `\"https://example.com\"` | URL input / anchor link |\n")
	b.WriteString("| `select` / `radio` | `string \\| number` | `\"published\"` | Dropdown / radio group |\n")
	b.WriteString("| `checkbox` / `multiselect` | `string[]` | `[\"tag-a\", \"tag-b\"]` | Checkbox group / multi-select |\n")
	b.WriteString("| `datepicker` | `string` (ISO date) | `\"2026-12-30\"` | Date picker |\n")
	b.WriteString("| `timepicker` | `string` | `\"14:30\"` | Time picker |\n")
	b.WriteString("| `datetimepicker` | `string` (RFC3339) | `\"2026-12-30T14:30:00Z\"` | Date-time picker |\n")
	b.WriteString("| `daterange` | `{ start, end }` | `{\"start\":\"2026-01-01\",\"end\":\"2026-12-31\"}` | Date range picker |\n")
	b.WriteString("| `file` / `image` | `string` (path) | `\"/uploads/cover.webp\"` | File upload / `<img>` using `{baseURL}{path}` |\n")
	b.WriteString("| `bool` / `toggle` | `boolean` | `true` | Checkbox / toggle switch |\n")
	b.WriteString("| `slider` / `rating` | `number` | `4` | Range slider / star rating |\n")
	b.WriteString("| `colorpicker` | `string` (hex) | `\"#0d9488\"` | Color picker + hex preview |\n")
	b.WriteString("| `group` / `section` | `object` | `{\"sub_key\": \"value\"}` | Nested form section |\n")
	b.WriteString("| `repeater` | `object[]` | `[{\"item\": \"A\"}]` | Dynamic add/remove list of rows |\n")
	b.WriteString("| `relation` / `autocomplete` | `string` (ObjectID) | `\"65f1a2b3c4d5e6f7a8b9c0d1\"` | Linked collection selector |\n")
	b.WriteString("| `is_array: true` | `T[]` | `[\"a\", \"b\"]` | Tag list or repeatable field wrapper |\n\n")

	b.WriteString("## Prompt Tip\n\n")
	b.WriteString("Paste or attach this file to your AI coding assistant and ask:\n\n")
	fmt.Fprintf(&b, "> Build a responsive frontend app for **%s** using the GoHeadless API endpoints, TypeScript interfaces, and sample records documented in this file.\n", name)

	return b.String()
}

func writeFieldsTable(b *strings.Builder, fields []domain.Field, prefix string) {
	if prefix == "" {
		b.WriteString("| Key | Label | Type | Required | Array | Searchable | Notes |\n")
		b.WriteString("| --- | --- | --- | --- | --- | --- | --- |\n")
	}
	for _, f := range fields {
		key := f.Key
		if prefix != "" {
			key = prefix + "." + f.Key
		}
		notes := []string{}
		if f.Unique {
			notes = append(notes, "unique")
		}
		if f.Description != "" {
			notes = append(notes, f.Description)
		}
		if len(f.Options) > 0 {
			opts := make([]string, 0, len(f.Options))
			for _, o := range f.Options {
				opts = append(opts, fmt.Sprintf("%v", o.Value))
			}
			notes = append(notes, "options: "+strings.Join(opts, ", "))
		}
		fmt.Fprintf(b, "| `%s` | %s | `%s` | %v | %v | %v | %s |\n",
			key, f.Label, f.Type, f.Required, f.IsArray, f.Searchable, strings.Join(notes, "; "))
		if len(f.Fields) > 0 {
			writeFieldsTable(b, f.Fields, key)
		}
	}
}

func writeTypeScriptInterface(b *strings.Builder, c domain.Collection) {
	name := toPascalCase(c.Slug)
	if name == "" {
		name = "RecordItem"
	}
	fmt.Fprintf(b, "export interface %s {\n", name)
	b.WriteString("  _id?: string;\n")
	for _, f := range c.Fields {
		opt := "?"
		if f.Required {
			opt = ""
		}
		fmt.Fprintf(b, "  %s%s: %s;\n", f.Key, opt, tsTypeForField(f))
	}
	b.WriteString("}\n")
}

func tsTypeForField(f domain.Field) string {
	base := "unknown"
	switch f.Type {
	case domain.TypeTextInput, domain.TypeTextArea, domain.TypeRichText,
		domain.TypeEmailInput, domain.TypePasswordInput, domain.TypePhoneInput,
		domain.TypeURLInput, domain.TypeDatePicker, domain.TypeTimePicker,
		domain.TypeDateTimePicker, domain.TypeFileUpload, domain.TypeImageUpload,
		domain.TypeColorPickerField, domain.TypeRelation, domain.TypeAutocomplete:
		base = "string"
	case domain.TypeNumberInput, domain.TypeSliderField, domain.TypeRatingField:
		base = "number"
	case domain.TypeBool, domain.TypeToggleField:
		base = "boolean"
	case domain.TypeDateRange:
		base = "{ start: string; end: string }"
	case domain.TypeSelect, domain.TypeRadio:
		if len(f.Options) > 0 {
			vals := make([]string, 0, len(f.Options))
			for _, o := range f.Options {
				raw, _ := json.Marshal(o.Value)
				vals = append(vals, string(raw))
			}
			base = strings.Join(vals, " | ")
		} else {
			base = "string | number"
		}
	case domain.TypeCheckbox, domain.TypeMultiSelect:
		base = "string[]"
	case domain.TypeFieldGroup, domain.TypeSection, domain.TypeTabs, domain.TypeGrid:
		base = "Record<string, unknown>"
	case domain.TypeRepeater:
		base = "Record<string, unknown>[]"
	}
	if f.IsArray {
		if strings.Contains(base, " | ") {
			return "(" + base + ")[]"
		}
		return base + "[]"
	}
	return base
}

func generateSampleRecord(fields []domain.Field) domain.Record {
	rec := make(domain.Record)
	for _, f := range fields {
		val := sampleValueForField(f)
		if f.IsArray {
			rec[f.Key] = []interface{}{val}
		} else {
			rec[f.Key] = val
		}
	}
	return rec
}

func sampleValueForField(f domain.Field) interface{} {
	if f.DefaultValue != nil {
		return f.DefaultValue
	}
	switch f.Type {
	case domain.TypeTextInput:
		return "Sample " + f.Label
	case domain.TypeTextArea:
		return "Short sample description for " + f.Label
	case domain.TypeRichText:
		return "<h2>Sample Heading</h2><p>Rich text content with <strong>formatting</strong>.</p>"
	case domain.TypeNumberInput:
		return 100
	case domain.TypeEmailInput:
		return "user@example.com"
	case domain.TypeURLInput:
		return "https://example.com"
	case domain.TypePhoneInput:
		return "+1 555-0100"
	case domain.TypeColorPickerField:
		return "#0d9488"
	case domain.TypeDatePicker:
		return "2026-12-30"
	case domain.TypeTimePicker:
		return "14:30"
	case domain.TypeDateTimePicker:
		return "2026-12-30T14:30:00Z"
	case domain.TypeDateRange:
		return map[string]string{"start": "2026-01-01", "end": "2026-12-31"}
	case domain.TypeFileUpload, domain.TypeImageUpload:
		return "/uploads/sample.png"
	case domain.TypeBool, domain.TypeToggleField:
		return true
	case domain.TypeSliderField, domain.TypeRatingField:
		return 4
	case domain.TypeSelect, domain.TypeRadio:
		if len(f.Options) > 0 {
			return f.Options[0].Value
		}
		return "option-1"
	case domain.TypeCheckbox, domain.TypeMultiSelect:
		if len(f.Options) > 0 {
			return []interface{}{f.Options[0].Value}
		}
		return []interface{}{"option-1"}
	case domain.TypeFieldGroup, domain.TypeSection, domain.TypeTabs, domain.TypeGrid:
		return generateSampleRecord(f.Fields)
	case domain.TypeRepeater:
		return []interface{}{generateSampleRecord(f.Fields)}
	case domain.TypeRelation, domain.TypeAutocomplete:
		return "65f1a2b3c4d5e6f7a8b9c0d1"
	default:
		return "sample"
	}
}

func toPascalCase(s string) string {
	var b strings.Builder
	capNext := true
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			capNext = true
			continue
		}
		if capNext {
			b.WriteRune(unicode.ToUpper(r))
			capNext = false
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
