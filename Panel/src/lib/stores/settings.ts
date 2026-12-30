import { writable } from 'svelte/store';
import { browser } from '$app/environment';
import { settingsApi } from '$lib/api/settings';
import {
	DEFAULT_SYSTEM_SETTINGS,
	type BorderRadiusPreset,
	type PublicSystemSettings,
	type SystemSettings,
	type ThemeSettings
} from '$lib/types/settings';
import { theme } from './theme';

function hexToRgb(hex: string): [number, number, number] | null {
	const m = /^#([0-9a-fA-F]{6})$/.exec(hex.trim());
	if (!m) return null;
	const n = parseInt(m[1], 16);
	return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
}

function darkenHex(hex: string, factor = 0.14): string {
	const rgb = hexToRgb(hex);
	if (!rgb) return hex;
	const [r, g, b] = rgb.map((v) => Math.max(0, Math.round(v * (1 - factor))));
	return `#${[r, g, b].map((v) => v.toString(16).padStart(2, '0')).join('')}`;
}

const RADIUS_SCALE: Record<BorderRadiusPreset, { sm: string; md: string; lg: string; xl: string }> = {
	sm: { sm: '0.2rem', md: '0.3rem', lg: '0.45rem', xl: '0.6rem' },
	md: { sm: '0.25rem', md: '0.375rem', lg: '0.5rem', xl: '0.75rem' },
	lg: { sm: '0.375rem', md: '0.5rem', lg: '0.75rem', xl: '1rem' },
	xl: { sm: '0.5rem', md: '0.75rem', lg: '1rem', xl: '1.25rem' }
};

export function applyThemeSettings(t: ThemeSettings) {
	if (!browser) return;
	const root = document.documentElement;
	const rgb = hexToRgb(t.primary_color);
	if (rgb) {
		const [r, g, b] = rgb;
		root.style.setProperty('--brand', t.primary_color);
		root.style.setProperty('--brand-hover', darkenHex(t.primary_color, 0.14));
		root.style.setProperty('--brand-rgb', `${r}, ${g}, ${b}`);
		root.style.setProperty('--brand-light', `rgba(${r}, ${g}, ${b}, 0.12)`);
		root.style.setProperty('--brand-subtle', `rgba(${r}, ${g}, ${b}, 0.05)`);
	}

	const scale = RADIUS_SCALE[t.border_radius] ?? RADIUS_SCALE.lg;
	root.style.setProperty('--radius-sm', scale.sm);
	root.style.setProperty('--radius-md', scale.md);
	root.style.setProperty('--radius-lg', scale.lg);
	root.style.setProperty('--radius-xl', scale.xl);

	if (!t.allow_user_theme_override) {
		theme.set(t.default_mode);
	}
}

export function applyFavicon(url: string) {
	if (!browser || !url) return;
	let link = document.querySelector<HTMLLinkElement>("link[rel*='icon']");
	if (!link) {
		link = document.createElement('link');
		link.rel = 'icon';
		document.head.appendChild(link);
	}
	link.href = url;
}

const initialPublic: PublicSystemSettings = {
	site: { ...DEFAULT_SYSTEM_SETTINGS.site },
	theme: { ...DEFAULT_SYSTEM_SETTINGS.theme },
	enable_api_docs: DEFAULT_SYSTEM_SETTINGS.api.enable_api_docs,
	maintenance_mode: DEFAULT_SYSTEM_SETTINGS.api.maintenance_mode,
	maintenance_message: DEFAULT_SYSTEM_SETTINGS.api.maintenance_message
};

function createSettingsStore() {
	const { subscribe, set } = writable<PublicSystemSettings>(initialPublic);

	return {
		subscribe,
		async loadPublic() {
			try {
				const pub = await settingsApi.getPublic();
				set(pub);
				applyThemeSettings(pub.theme);
				if (pub.site.favicon_url) applyFavicon(pub.site.favicon_url);
				return pub;
			} catch {
				return initialPublic;
			}
		},
		applyFromFull(full: SystemSettings) {
			const pub: PublicSystemSettings = {
				site: { ...full.site },
				theme: { ...full.theme },
				enable_api_docs: full.api.enable_api_docs,
				maintenance_mode: full.api.maintenance_mode,
				maintenance_message: full.api.maintenance_message
			};
			set(pub);
			applyThemeSettings(pub.theme);
			if (pub.site.favicon_url) applyFavicon(pub.site.favicon_url);
		}
	};
}

export const systemSettings = createSettingsStore();
