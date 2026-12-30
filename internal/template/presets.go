package template

import (
	"time"

	"GoHeadless/internal/domain"
)

func buildPresets() map[string]templatePackage {
	articlePkg := templatePackage{
		Manifest: Manifest{
			Name:        "Article & Blog App",
			Description: "Complete blog starter with authors, categories, and rich-text articles plus sample records.",
			Version:     "1.0.0",
			Group:       "Blog",
			ExportedAt:  time.Now().UTC(),
		},
		Collections: []domain.Collection{
			{
				Name:        "Authors",
				Slug:        "authors",
				Group:       "Blog",
				Description: "Writers and editors contributing articles.",
				Access:      &domain.AccessControl{IsPublic: true},
				Fields: []domain.Field{
					{Key: "name", Label: "Full Name", Type: domain.TypeTextInput, Required: true, Searchable: true},
					{Key: "email", Label: "Email", Type: domain.TypeEmailInput, Unique: true, Searchable: true},
					{Key: "bio", Label: "Bio", Type: domain.TypeTextArea, Searchable: true},
					{Key: "avatar", Label: "Avatar", Type: domain.TypeImageUpload},
				},
			},
			{
				Name:        "Categories",
				Slug:        "categories",
				Group:       "Blog",
				Description: "Topics used to organize articles.",
				Access:      &domain.AccessControl{IsPublic: true},
				Fields: []domain.Field{
					{Key: "name", Label: "Name", Type: domain.TypeTextInput, Required: true, Searchable: true},
					{Key: "slug", Label: "Slug", Type: domain.TypeTextInput, Required: true, Unique: true, Searchable: true},
					{Key: "color", Label: "Color", Type: domain.TypeColorPickerField, DefaultValue: "#0d9488"},
				},
			},
			{
				Name:        "Articles",
				Slug:        "articles",
				Group:       "Blog",
				Description: "Long-form editorial articles with rich text body and publishing metadata.",
				Access:      &domain.AccessControl{IsPublic: true},
				Fields: []domain.Field{
					{Key: "title", Label: "Title", Type: domain.TypeTextInput, Required: true, Searchable: true},
					{Key: "slug", Label: "Slug", Type: domain.TypeTextInput, Required: true, Unique: true, Searchable: true},
					{Key: "excerpt", Label: "Excerpt", Type: domain.TypeTextArea, Searchable: true},
					{Key: "body", Label: "Body", Type: domain.TypeRichText, Required: true, Searchable: true},
					{Key: "cover_image", Label: "Cover Image", Type: domain.TypeImageUpload},
					{Key: "tags", Label: "Tags", Type: domain.TypeTextInput, IsArray: true, Searchable: true},
					{Key: "author", Label: "Author Name", Type: domain.TypeTextInput, Searchable: true},
					{Key: "category", Label: "Category", Type: domain.TypeSelect, Searchable: true, Options: []domain.Option{
						{Label: "Engineering", Value: "engineering"},
						{Label: "Product", Value: "product"},
						{Label: "Guides", Value: "guides"},
					}},
					{Key: "published", Label: "Published", Type: domain.TypeToggleField, DefaultValue: false},
					{Key: "published_at", Label: "Published Date", Type: domain.TypeDatePicker},
				},
			},
		},
		Records: map[string][]domain.Record{
			"authors": {
				{"name": "Alex Rivera", "email": "alex@example.com", "bio": "Staff Engineer writing about Go, APIs, and modern CMS architecture."},
				{"name": "Maya Chen", "email": "maya@example.com", "bio": "Product Designer focused on editorial workflows and design systems."},
			},
			"categories": {
				{"name": "Engineering", "slug": "engineering", "color": "#0d9488"},
				{"name": "Product", "slug": "product", "color": "#4f46e5"},
				{"name": "Guides", "slug": "guides", "color": "#d97706"},
			},
			"articles": {
				{
					"title":        "Getting Started with GoHeadless CMS",
					"slug":         "getting-started-with-goheadless",
					"excerpt":      "Learn how to model content schemas, manage records, and consume REST APIs in minutes.",
					"body":         "<h2>Welcome to GoHeadless</h2><p>GoHeadless lets you define <strong>dynamic content schemas</strong> and immediately expose clean REST endpoints backed by MongoDB.</p><ul><li>Create collections with rich field types</li><li>Protect endpoints with role-based access control</li><li>Export and reuse templates as ZIP packages</li></ul>",
					"tags":         []interface{}{"cms", "golang", "guide"},
					"author":       "Alex Rivera",
					"category":     "guides",
					"published":    true,
					"published_at": "2026-12-01",
				},
				{
					"title":        "Designing Editorial Workflows That Scale",
					"slug":         "designing-editorial-workflows",
					"excerpt":      "Practical tips for organizing collections into groups and keeping schemas clean.",
					"body":         "<h2>Keep Your Content Organized</h2><p>Grouping collections by domain—such as <em>Blog</em>, <em>E-Commerce</em>, or <em>Marketing</em>—keeps your admin sidebar clear even as your API grows.</p><blockquote>Good content modeling saves hours on every frontend release.</blockquote>",
					"tags":         []interface{}{"design", "workflow"},
					"author":       "Maya Chen",
					"category":     "product",
					"published":    true,
					"published_at": "2026-12-15",
				},
			},
		},
		Roles: []RoleTemplate{
			{
				Name:        "Editor",
				Description: "Can manage articles, authors, and categories.",
				Permissions: []domain.Permission{
					{CollectionSlug: "articles", Actions: []string{"create", "read", "update", "delete"}},
					{CollectionSlug: "authors", Actions: []string{"create", "read", "update"}},
					{CollectionSlug: "categories", Actions: []string{"create", "read", "update"}},
				},
			},
			{
				Name:        "Author",
				Description: "Can draft and update articles and read taxonomy.",
				Permissions: []domain.Permission{
					{CollectionSlug: "articles", Actions: []string{"create", "read", "update"}},
					{CollectionSlug: "authors", Actions: []string{"read"}},
					{CollectionSlug: "categories", Actions: []string{"read"}},
				},
			},
		},
		Users: []UserTemplate{
			{
				Username:     "editor_demo",
				Email:        "editor@example.com",
				Password:     "ChangeMe123!",
				RoleName:     "Editor",
				RoleNames:    []string{"Editor", "Author"},
				ActiveStatus: true,
			},
		},
	}

	catalogPkg := templatePackage{
		Manifest: Manifest{
			Name:        "Product Catalog",
			Description: "Starter e-commerce catalog collection with pricing, stock, SKU, and sample products.",
			Version:     "1.0.0",
			Group:       "E-Commerce",
			ExportedAt:  time.Now().UTC(),
		},
		Collections: []domain.Collection{
			{
				Name:        "Products",
				Slug:        "products",
				Group:       "E-Commerce",
				Description: "Storefront products with inventory and merchandising fields.",
				Access:      &domain.AccessControl{IsPublic: true},
				Fields: []domain.Field{
					{Key: "name", Label: "Product Name", Type: domain.TypeTextInput, Required: true, Searchable: true},
					{Key: "sku", Label: "SKU", Type: domain.TypeTextInput, Required: true, Unique: true, Searchable: true},
					{Key: "price", Label: "Price (USD)", Type: domain.TypeNumberInput, Required: true},
					{Key: "stock", Label: "Stock Quantity", Type: domain.TypeNumberInput, DefaultValue: 0},
					{Key: "description", Label: "Description", Type: domain.TypeRichText, Searchable: true},
					{Key: "image", Label: "Product Image", Type: domain.TypeImageUpload},
					{Key: "featured", Label: "Featured", Type: domain.TypeToggleField, DefaultValue: false},
					{Key: "tags", Label: "Tags", Type: domain.TypeTextInput, IsArray: true, Searchable: true},
				},
			},
		},
		Records: map[string][]domain.Record{
			"products": {
				{
					"name":        "Mechanical Keyboard 75%",
					"sku":         "KB-75-BLK",
					"price":       129.0,
					"stock":       42,
					"description": "<p>Compact hot-swappable mechanical keyboard with anodized aluminum frame.</p>",
					"featured":    true,
					"tags":        []interface{}{"hardware", "peripherals"},
				},
				{
					"name":        "Ergonomic Desk Lamp",
					"sku":         "DL-02-WHT",
					"price":       64.5,
					"stock":       18,
					"description": "<p>Stepless dimming LED desk lamp with warm-to-cool color temperature control.</p>",
					"featured":    false,
					"tags":        []interface{}{"workspace", "lighting"},
				},
			},
		},
		Roles: []RoleTemplate{
			{
				Name:        "Merchandiser",
				Description: "Manages product catalog items and inventory.",
				Permissions: []domain.Permission{
					{CollectionSlug: "products", Actions: []string{"create", "read", "update", "delete"}},
				},
			},
		},
		Users: []UserTemplate{
			{
				Username:     "catalog_manager",
				Email:        "catalog@example.com",
				Password:     "ChangeMe123!",
				RoleName:     "Merchandiser",
				ActiveStatus: true,
			},
		},
	}

	return map[string]templatePackage{
		"article-app":     articlePkg,
		"product-catalog": catalogPkg,
	}
}
