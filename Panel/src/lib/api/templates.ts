import { get as getStore } from 'svelte/store';
import { auth } from '$lib/stores/auth';
import { get, post, postForm, ApiError } from './client';

export interface PresetSummary {
	id: string;
	name: string;
	description: string;
	group: string;
	collections: string[];
	record_count: number;
	role_count: number;
	user_count: number;
}

export interface TemplateImportResult {
	template_name: string;
	group?: string;
	created: string[];
	updated: string[];
	skipped: string[];
	records_imported: number;
	roles_created: string[];
	roles_updated: string[];
	roles_skipped: string[];
	users_created: string[];
	users_skipped: string[];
	errors?: string[];
}

export interface ExportTemplateParams {
	slugs?: string[];
	include_records?: boolean;
	include_roles?: boolean;
	include_users?: boolean;
	name?: string;
	description?: string;
	group?: string;
}

export interface ImportTemplateOptions {
	mode?: 'skip' | 'overwrite';
	group_override?: string;
	include_records?: boolean;
	include_roles?: boolean;
	include_users?: boolean;
}

async function downloadZip(url: string, fallbackFilename: string) {
	const token = getStore(auth).token;
	const res = await fetch(url, {
		headers: token ? { Authorization: `Bearer ${token}` } : {}
	});
	if (!res.ok) {
		let message = `HTTP ${res.status}`;
		try {
			const body = await res.json();
			message = body.error ?? body.message ?? message;
		} catch {
			// ignore
		}
		throw new ApiError(res.status, message);
	}

	const blob = await res.blob();
	const disp = res.headers.get('content-disposition') ?? '';
	const match = /filename="?([^";]+)"?/i.exec(disp);
	const filename = match?.[1] ?? fallbackFilename;

	const a = document.createElement('a');
	const objUrl = URL.createObjectURL(blob);
	a.href = objUrl;
	a.download = filename;
	document.body.appendChild(a);
	a.click();
	a.remove();
	setTimeout(() => URL.revokeObjectURL(objUrl), 1000);
}

export const templatesApi = {
	listPresets: () => get<PresetSummary[]>('/admin/templates/presets'),

	installPreset: (id: string, opts: ImportTemplateOptions = {}) =>
		post<TemplateImportResult>(`/admin/templates/presets/${encodeURIComponent(id)}/install`, opts),

	downloadPreset: (id: string) =>
		downloadZip(`/api/v1/admin/templates/presets/${encodeURIComponent(id)}/download`, `${id}.zip`),

	downloadPresetAIContext: (id: string) =>
		downloadZip(
			`/api/v1/admin/templates/presets/${encodeURIComponent(id)}/ai-context`,
			`${id}-ai-context.md`
		),

	exportZip: (params: ExportTemplateParams = {}) => {
		const qs = new URLSearchParams();
		if (params.slugs && params.slugs.length > 0) qs.set('slugs', params.slugs.join(','));
		if (params.include_records !== undefined) qs.set('include_records', String(params.include_records));
		if (params.include_roles !== undefined) qs.set('include_roles', String(params.include_roles));
		if (params.include_users !== undefined) qs.set('include_users', String(params.include_users));
		if (params.name?.trim()) qs.set('name', params.name.trim());
		if (params.description?.trim()) qs.set('description', params.description.trim());
		if (params.group?.trim()) qs.set('group', params.group.trim());
		return downloadZip(`/api/v1/admin/templates/export?${qs.toString()}`, 'template.zip');
	},

	downloadAIContext: (params: ExportTemplateParams = {}) => {
		const qs = new URLSearchParams();
		if (params.slugs && params.slugs.length > 0) qs.set('slugs', params.slugs.join(','));
		if (params.include_records !== undefined) qs.set('include_records', String(params.include_records));
		if (params.include_roles !== undefined) qs.set('include_roles', String(params.include_roles));
		if (params.include_users !== undefined) qs.set('include_users', String(params.include_users));
		if (params.name?.trim()) qs.set('name', params.name.trim());
		if (params.description?.trim()) qs.set('description', params.description.trim());
		if (params.group?.trim()) qs.set('group', params.group.trim());
		return downloadZip(`/api/v1/admin/templates/ai-context?${qs.toString()}`, 'ai-context.md');
	},

	fetchAIContextText: async (params: ExportTemplateParams = {}): Promise<string> => {
		const qs = new URLSearchParams();
		if (params.slugs && params.slugs.length > 0) qs.set('slugs', params.slugs.join(','));
		if (params.include_records !== undefined) qs.set('include_records', String(params.include_records));
		if (params.include_roles !== undefined) qs.set('include_roles', String(params.include_roles));
		if (params.include_users !== undefined) qs.set('include_users', String(params.include_users));
		if (params.name?.trim()) qs.set('name', params.name.trim());
		if (params.description?.trim()) qs.set('description', params.description.trim());
		if (params.group?.trim()) qs.set('group', params.group.trim());
		const token = getStore(auth).token;
		const res = await fetch(`/api/v1/admin/templates/ai-context?${qs.toString()}`, {
			headers: token ? { Authorization: `Bearer ${token}` } : {}
		});
		if (!res.ok) {
			throw new ApiError(res.status, `HTTP ${res.status}`);
		}
		return res.text();
	},

	downloadAIGuide: () =>
		downloadZip('/api/v1/admin/templates/ai-guide', 'goheadless-template-ai-guide.md'),

	fetchAIGuideText: async (): Promise<string> => {
		const token = getStore(auth).token;
		const res = await fetch('/api/v1/admin/templates/ai-guide', {
			headers: token ? { Authorization: `Bearer ${token}` } : {}
		});
		if (!res.ok) {
			throw new ApiError(res.status, `HTTP ${res.status}`);
		}
		return res.text();
	},

	importZip: (file: File, opts: ImportTemplateOptions = {}) => {
		const fd = new FormData();
		fd.append('file', file);
		if (opts.mode) fd.append('mode', opts.mode);
		if (opts.group_override?.trim()) fd.append('group_override', opts.group_override.trim());
		if (opts.include_records !== undefined) fd.append('include_records', String(opts.include_records));
		if (opts.include_roles !== undefined) fd.append('include_roles', String(opts.include_roles));
		if (opts.include_users !== undefined) fd.append('include_users', String(opts.include_users));
		return postForm<TemplateImportResult>('/admin/templates/import', fd);
	}
};
