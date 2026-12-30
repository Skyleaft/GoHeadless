export type ThemeMode = 'light' | 'dark' | 'system';
export type BorderRadiusPreset = 'sm' | 'md' | 'lg' | 'xl';

export interface SiteSettings {
	site_name: string;
	tagline: string;
	site_url: string;
	logo_url: string;
	favicon_url: string;
	footer_text: string;
	support_email: string;
	default_locale: string;
	timezone: string;
}

export interface ThemeSettings {
	default_mode: ThemeMode;
	primary_color: string;
	border_radius: BorderRadiusPreset;
	sidebar_default_collapsed: boolean;
	allow_user_theme_override: boolean;
}

export interface APISettings {
	default_page_size: number;
	max_page_size: number;
	enable_api_docs: boolean;
	maintenance_mode: boolean;
	maintenance_message: string;
}

export interface MediaSettings {
	max_upload_mb: number;
	allowed_extensions: string[];
}

export interface SecuritySettings {
	session_timeout_hours: number;
	min_password_length: number;
	allow_public_registration: boolean;
}

export interface SystemSettings {
	id?: string;
	site: SiteSettings;
	theme: ThemeSettings;
	api: APISettings;
	media: MediaSettings;
	security: SecuritySettings;
	updated_at?: string;
}

export interface PublicSystemSettings {
	site: SiteSettings;
	theme: ThemeSettings;
	enable_api_docs: boolean;
	maintenance_mode: boolean;
	maintenance_message: string;
}

export const DEFAULT_SYSTEM_SETTINGS: SystemSettings = {
	id: 'default',
	site: {
		site_name: 'GoHeadless',
		tagline: 'Admin Console',
		site_url: '',
		logo_url: '',
		favicon_url: '',
		footer_text: '',
		support_email: '',
		default_locale: 'en',
		timezone: 'UTC'
	},
	theme: {
		default_mode: 'system',
		primary_color: '#0d9488',
		border_radius: 'lg',
		sidebar_default_collapsed: false,
		allow_user_theme_override: true
	},
	api: {
		default_page_size: 20,
		max_page_size: 100,
		enable_api_docs: true,
		maintenance_mode: false,
		maintenance_message:
			'The system is currently undergoing scheduled maintenance. Please check back soon.'
	},
	media: {
		max_upload_mb: 10,
		allowed_extensions: ['jpg', 'jpeg', 'png', 'webp', 'gif', 'svg', 'pdf']
	},
	security: {
		session_timeout_hours: 24,
		min_password_length: 8,
		allow_public_registration: false
	}
};

export const BRAND_COLOR_PRESETS: { label: string; value: string }[] = [
	{ label: 'Teal', value: '#0d9488' },
	{ label: 'Indigo', value: '#4f46e5' },
	{ label: 'Blue', value: '#2563eb' },
	{ label: 'Emerald', value: '#059669' },
	{ label: 'Violet', value: '#7c3aed' },
	{ label: 'Rose', value: '#e11d48' },
	{ label: 'Amber', value: '#d97706' },
	{ label: 'Slate', value: '#475569' }
];
