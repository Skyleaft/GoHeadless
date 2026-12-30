<script lang="ts">
	import { goto } from '$app/navigation';
	import type { Field, ContentRecord } from '$lib/types/collection';
	import FieldRenderer from './FieldRenderer.svelte';
	import { uploadApi } from '$lib/api/upload';
	import { Badge, Button, Card, EmptyState, Icon } from '$lib/shared';

	interface Props {
		fields: Field[];
		initial?: ContentRecord;
		loading?: boolean;
		collectionSlug: string;
		onsubmit?: (data: ContentRecord) => void;
	}

	let { fields, initial, loading = false, collectionSlug, onsubmit }: Props = $props();

	function buildDefaults(fieldsList: Field[]): ContentRecord {
		return Object.fromEntries(
			fieldsList.map((f) => [
				f.key,
				f.is_array
					? []
					: (f.default_value ?? (f.type === 'bool' || f.type === 'toggle' ? false : ''))
			])
		);
	}

	// Initialize record data, merging schema defaults so optional fields aren't undefined
	let data = $state<ContentRecord>({
		...buildDefaults(fields),
		...(initial ?? {})
	});

	let requiredFields = $derived(fields.filter((f) => f.required));
	let filledRequired = $derived(
		requiredFields.filter((f) => {
			const v = data[f.key];
			if (typeof v === 'boolean') return true;
			if (Array.isArray(v)) return v.length > 0;
			return v !== null && v !== undefined && String(v).trim() !== '';
		}).length
	);

	function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		onsubmit?.(data);
	}

	function extractFilePaths(fieldsList: Field[], dataObj: any): string[] {
		if (!dataObj) return [];
		let paths: string[] = [];

		for (const field of fieldsList) {
			const val = dataObj[field.key];
			if (!val) continue;

			if (field.type === 'file' || field.type === 'image') {
				if (field.is_array && Array.isArray(val)) {
					paths.push(...val);
				} else if (typeof val === 'string') {
					paths.push(val);
				}
			} else if (field.fields && (field.type === 'group' || field.type === 'repeater')) {
				if (Array.isArray(val)) {
					for (const item of val) {
						paths.push(...extractFilePaths(field.fields, item));
					}
				} else {
					paths.push(...extractFilePaths(field.fields, val));
				}
			}
		}
		return paths
			.filter(
				(p) => typeof p === 'string' && (p.startsWith('/uploads') || p.startsWith('\\uploads'))
			)
			.map((p) => p.replace(/\\/g, '/'));
	}

	let isCanceling = $state(false);

	async function handleCancel() {
		// Clean up newly uploaded files when canceling a Create Record form
		if (!initial && data) {
			const pathsToDelete = extractFilePaths(fields, data);
			if (pathsToDelete.length > 0) {
				isCanceling = true;
				await Promise.all(
					pathsToDelete.map((path) =>
						uploadApi.delete(path).catch((err) => console.log('Delete fail:', err))
					)
				);
				isCanceling = false;
			}
		}

		goto(`/content/${collectionSlug}`);
	}
</script>

<form onsubmit={handleSubmit} class="gap-6 flex flex-col">
	<Card padding="lg">
		{#snippet header()}
			<div class="gap-2 flex flex-wrap items-center justify-between">
				<div>
					<h2 class="text-sm font-semibold text-[var(--text-primary)]">
						{initial ? 'Edit Entry' : 'Entry Fields'}
					</h2>
					<p class="mt-0.5 text-xs text-[var(--text-muted)]">
						{fields.length} field{fields.length !== 1 ? 's' : ''} in this schema
					</p>
				</div>
				{#if requiredFields.length > 0}
					<Badge variant={filledRequired === requiredFields.length ? 'success' : 'warning'}>
						{filledRequired} / {requiredFields.length} required
					</Badge>
				{/if}
			</div>
		{/snippet}

		{#if fields.length === 0}
			<EmptyState
				icon="layers"
				title="No fields defined"
				description="Add fields to this collection schema before creating records."
			>
				<Button href="/collections/{collectionSlug}/edit" variant="primary" size="sm">
					<Icon name="edit" size={14} />
					Edit Schema
				</Button>
			</EmptyState>
		{:else}
			<div class="gap-5 flex flex-col">
				{#each fields as field (field.key)}
					<FieldRenderer {field} bind:data />
				{/each}
			</div>
		{/if}
	</Card>

	<!-- Action Bar -->
	<div class="flex flex-wrap items-center justify-between gap-3 border-t border-[var(--border)] pt-5 pb-6">
		<span class="text-xs sm:inline hidden text-[var(--text-muted)]">
			{#if requiredFields.length > 0 && filledRequired < requiredFields.length}
				Fill in all required fields before saving.
			{:else if fields.length > 0}
				Ready to save.
			{/if}
		</span>
		<div class="gap-3 ml-auto flex items-center">
			<Button
				type="button"
				variant="ghost"
				onclick={handleCancel}
				loading={isCanceling}
				disabled={loading || isCanceling}
			>
				Cancel
			</Button>
			<Button
				type="submit"
				variant="primary"
				{loading}
				disabled={fields.length === 0 || isCanceling}
			>
				{#if loading}
					Saving…
				{:else}
					<Icon name="check" size={15} />
					{initial ? 'Save Changes' : 'Create Record'}
				{/if}
			</Button>
		</div>
	</div>
</form>
