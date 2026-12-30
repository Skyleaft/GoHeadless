import { get, put, post } from './client';
import type { PublicSystemSettings, SystemSettings } from '$lib/types/settings';

export const settingsApi = {
	getPublic: () => get<PublicSystemSettings>('/settings/public'),
	get: () => get<SystemSettings>('/admin/settings'),
	update: (settings: SystemSettings) => put<SystemSettings>('/admin/settings', settings),
	reset: () => post<SystemSettings>('/admin/settings/reset', {})
};
