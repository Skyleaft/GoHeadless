# GoHeadless Template ZIP — AI Generator Context

Use this specification to generate a valid **GoHeadless Collection Template (`.zip`)** that can be imported directly at **Admin Console → Templates → Import Template (.zip)**.

## 1. Required ZIP Archive Structure

```text
template.zip
├── manifest.json                 # Required metadata for the template package
├── collections/
│   ├── <slug>.json               # One JSON file per collection schema
│   └── ...
├── records/                      # Optional sample records (must match collection slug)
│   ├── <slug>.json               # JSON array of record objects
│   └── ...
├── roles.json                    # Optional roles and CRUD permissions per collection
└── users.json                    # Optional sample users mapped by role_name
```

Rules:
- Every collection file in `collections/<slug>.json` MUST use a unique lowercase slug (`a-z`, `0-9`, `-`, `_`).
- Every file in `records/<slug>.json` MUST be a JSON array (`[ ... ]`) of plain objects.
- Do NOT include MongoDB `_id` or `id` fields in collections or sample records (GoHeadless generates fresh IDs on import).
- Do NOT use path traversal (`..`) or absolute paths inside the ZIP.

---

## 2. `manifest.json` Schema

```json
{
  "name": "Article & Blog App",
  "description": "Blog starter with authors, categories, and rich-text articles.",
  "version": "1.0.0",
  "group": "Blog",
  "exported_at": "2026-12-30T00:00:00Z",
  "collections": [
    {
      "slug": "articles",
      "name": "Articles",
      "group": "Blog",
      "record_count": 2
    }
  ],
  "role_count": 2,
  "user_count": 1
}
```

---

## 3. `collections/<slug>.json` Schema

```json
{
  "name": "Articles",
  "slug": "articles",
  "group": "Blog",
  "description": "Editorial articles with rich text body.",
  "access": {
    "is_public": true,
    "allowed_roles": [],
    "crud_policy": {
      "create": [],
      "read": [],
      "update": [],
      "delete": []
    }
  },
  "fields": [
    {
      "key": "title",
      "label": "Title",
      "type": "text",
      "placeholder": "Enter article title",
      "default_value": null,
      "required": true,
      "unique": false,
      "description": "Headline shown on listings.",
      "is_array": false,
      "searchable": true,
      "internal": false
    }
  ]
}
```

### Optional `Field` Properties

| Property | Type | Description |
| --- | --- | --- |
| `key` | `string` (required) | JSON field key (`snake_case`) |
| `label` | `string` | Human-readable label shown in CMS form |
| `type` | `string` (required) | Exact field type string from Section 4 |
| `placeholder` | `string` | Input placeholder text |
| `default_value` | `any` | Default value for new records |
| `required` | `boolean` | Reject record save if missing |
| `unique` | `boolean` | Mark field as unique |
| `description` | `string` | Helper text shown below input |
| `searchable` | `boolean` | Include in `?search=` queries |
| `internal` | `boolean` | Hide from anonymous public `GET` responses |
| `is_array` | `boolean` | Store an array of values of this type (e.g. tags) |
| `array_config` | `object` | `{ "min_items": 1, "max_items": 10, "unique_items": true }` |
| `options` | `Option[]` | For `select`, `radio`, `checkbox`, `multiselect`: `[{ "label": "Draft", "value": "draft" }]` |
| `validation` | `object` | `{ "min": 0, "max": 100, "min_length": 3, "max_length": 120, "regex": "" }` |
| `logic` | `object` | Conditional visibility: `{ "show_if": { "field": "type", "equals": "video" } }` |
| `fields` | `Field[]` | Nested sub-fields for `group`, `section`, `tabs`, `grid`, `repeater` |
| `relation` | `object` | For `relation`/`autocomplete`: `{ "collection": "authors", "field": "name" }` |

---

## 4. All Valid Component Field Types & Sample Record Values

| `type` | Sample Record Value | Notes |
| --- | --- | --- |
| `text` | `"Hello World"` | Single-line input; set `is_array: true` for tags |
| `textarea` | `"Short summary paragraph."` | Multi-line plain text |
| `richtext` | `"<h2>Heading</h2><p>HTML body</p>"` | Edra rich text editor (stores HTML string) |
| `number` | `129.5` | Numeric value (supports `validation.min/max`) |
| `email` | `"alex@example.com"` | Email address string |
| `password` | `"Secret123!"` | Password string |
| `phone` | `"+1 555-0100"` | Phone number string |
| `url` | `"https://example.com"` | URL string |
| `select` | `"published"` | Requires `options` array |
| `radio` | `"standard"` | Requires `options` array |
| `checkbox` | `["news", "updates"]` | Requires `options` array |
| `multiselect` | `["design", "go"]` | Requires `options` array |
| `datepicker` | `"2026-12-30"` | ISO date `YYYY-MM-DD` |
| `timepicker` | `"14:30"` | 24h time `HH:MM` |
| `datetimepicker` | `"2026-12-30T14:30:00Z"` | RFC3339 datetime |
| `daterange` | `{ "start": "2026-01-01", "end": "2026-12-31" }` | Start/end date object |
| `file` | `"/uploads/doc.pdf"` | Relative path string |
| `image` | `"/uploads/cover.webp"` | Relative path string (or empty `""`) |
| `bool` | `true` | Simple boolean |
| `toggle` | `true` | Boolean rendered as switch |
| `slider` | `75` | Number rendered as range slider |
| `rating` | `4` | Number rendered as star rating |
| `colorpicker` | `"#0d9488"` | 6-digit hex color string |
| `section` | `{ "meta_title": "..." }` | Nested object using `fields` |
| `group` | `{ "city": "Jakarta", "country": "ID" }` | Nested object using `fields` |
| `tabs` | `{ "tab_field": "value" }` | Nested object using `fields` |
| `grid` | `{ "col_a": "value" }` | Nested object using `fields` |
| `repeater` | `[{ "label": "Item 1", "url": "/" }]` | Array of objects using `fields` |
| `relation` | `"65f1a2b3c4d5e6f7a8b9c0d1"` | ObjectID hex string (requires `relation`) |
| `autocomplete` | `"65f1a2b3c4d5e6f7a8b9c0d1"` | ObjectID hex string (requires `relation`) |

---

## 5. Complete Example (`records/articles.json`)

```json
[
  {
    "title": "Getting Started with GoHeadless",
    "slug": "getting-started-with-goheadless",
    "excerpt": "Define dynamic schemas and consume REST APIs in minutes.",
    "body": "<h2>Welcome</h2><p>GoHeadless makes content modeling fast and portable.</p>",
    "tags": ["cms", "golang"],
    "status": "published",
    "featured": true,
    "published_at": "2026-12-30",
    "seo": {
      "meta_title": "Getting Started",
      "meta_description": "Quickstart guide for GoHeadless CMS."
    }
  }
]
```

---

## 6. Optional `roles.json` & `users.json`

### `roles.json`

```json
[
  {
    "name": "Editor",
    "description": "Can manage articles and taxonomy.",
    "permissions": [
      { "collection_slug": "articles", "actions": ["create", "read", "update", "delete"] },
      { "collection_slug": "categories", "actions": ["read"] }
    ]
  }
]
```

### `users.json`

```json
[
  {
    "username": "editor_demo",
    "email": "editor@example.com",
    "avatar_url": "/uploads/editor-avatar.webp",
    "password": "ChangeMe123!",
    "role_names": ["Editor", "Author"],
    "active_status": true
  }
]
```

Notes:
- Supports multiple roles via `role_names` (and legacy single `role_name`). Every role name MUST match a role in `roles.json` (or an existing role in the database).
- `avatar_url` is optional (relative `/uploads/...` path or empty string).
- Passwords are hashed with bcrypt on import (never export `password_hash`).
- Imported users can NEVER receive `is_initial_admin: true`.
- Users can also use `/forgot-password` and `/reset-password?token=...` via `POST /api/v1/auth/forgot-password` and `POST /api/v1/auth/reset-password`.

---

## 7. Prompt Template (Copy & Paste to AI)

> Using the GoHeadless Template ZIP specification above, generate a complete `template.zip` for a **[DESCRIBE YOUR APP, e.g. Real Estate Listing / Recipe Blog / SaaS Docs]** app under group **"[GROUP NAME]"**.
> Include:
> 1. `manifest.json`
> 2. `collections/<slug>.json` for each collection (using appropriate field types including `richtext`, `select`, `group`, `repeater`, `is_array`)
> 3. `records/<slug>.json` with 2–3 realistic sample records per collection
> 4. `roles.json` and `users.json` with sensible roles, permissions, and sample users
> Provide either the downloadable `template.zip` or a single Python script using `zipfile` that writes `template.zip` locally.
