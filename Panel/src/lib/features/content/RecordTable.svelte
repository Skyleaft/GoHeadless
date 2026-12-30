<script lang="ts">
	import {
		createTable,
		createSnippetRender,
		Render
	} from '@humanspeak/svelte-headless-table';
	import type { Field, ContentRecord } from '$lib/types/collection';
	import Badge from '$lib/shared/Badge.svelte';
	import Button from '$lib/shared/Button.svelte';
	import ConfirmDialog from '$lib/shared/ConfirmDialog.svelte';
	import EmptyState from '$lib/shared/EmptyState.svelte';
	import Icon from '$lib/shared/Icon.svelte';
	import { getFileUrl } from '$lib/utils/path';

	interface Props {
		fields: Field[];
		records: ContentRecord[];
		collectionSlug: string;
		ondelete?: (id: string) => void;
		loading?: boolean;
		canUpdate?: boolean;
		canDelete?: boolean;
		/** Current `sort` query value, e.g. `title` or `-created_at` */
		sortParam?: string | null;
		onSortClick?: (fieldKey: string) => void;
		/** Total matching rows (when paginated); falls back to records.length */
		totalCount?: number;
	}

	let {
		fields,
		records,
		collectionSlug,
		ondelete,
		loading = false,
		canUpdate = true,
		canDelete = true,
		sortParam = null,
		onSortClick,
		totalCount
	}: Props = $props();

	let deleteTarget = $state<string | null>(null);
	let deleteLoading = $state(false);

	// Flatten leaf fields (skip pure layout containers)
	let displayFields = $derived(
		fields.filter((f) => !['section', 'tabs', 'grid'].includes(f.type)).slice(0, 8)
	);

	function formatValue(val: unknown): string {
		if (val === null || val === undefined) return '—';
		if (typeof val === 'boolean') return val ? 'Yes' : 'No';
		if (typeof val === 'object') return JSON.stringify(val).slice(0, 60) + '…';
		const s = String(val);
		return s.length > 80 ? s.slice(0, 80) + '…' : s;
	}

	function getRecordId(record: ContentRecord): string {
		return (record._id as string) ?? (record.id as string) ?? '';
	}

	async function handleDelete() {
		if (!deleteTarget) return;
		deleteLoading = true;
		await ondelete?.(deleteTarget);
		deleteLoading = false;
		deleteTarget = null;
	}

	const table = createTable<ContentRecord>(() => records);

	let tableColumns = $derived([
		table.display({
			id: '_id',
			header: 'ID',
			cell: ({ row }) =>
				createSnippetRender(idCell, row.isData() ? getRecordId(row.original) : '')
		}),
		...displayFields.map((field) =>
			table.column({
				id: field.key,
				accessor: (r) => r[field.key],
				header: () => createSnippetRender(fieldHeader, field),
				cell: ({ value }) => createSnippetRender(fieldCell, { field, value })
			})
		),
		table.display({
			id: '_actions',
			header: 'Actions',
			cell: ({ row }) =>
				createSnippetRender(actionsCell, row.isData() ? getRecordId(row.original) : '')
		})
	]);

	let vm = $derived(
		table.createViewModel(tableColumns, {
			rowDataId: (r, i) => getRecordId(r) || String(i),
			reuseKey: `${collectionSlug}:${displayFields.map((f) => f.key).join(',')}`
		})
	);
</script>

{#snippet idCell(id: string)}
	<code class="rounded bg-[var(--surface-alt)] px-1.5 py-0.5 font-mono text-xs text-[var(--text-muted)]">
		{id.slice(-8)}
	</code>
{/snippet}

{#snippet fieldHeader(field: Field)}
	{#if onSortClick}
		<button
			type="button"
			class="flex max-w-full cursor-pointer items-center gap-2 text-left transition-colors hover:text-[var(--text-primary)]"
			onclick={() => onSortClick?.(field.key)}
		>
			<span class="truncate">{field.label || field.key}</span>
			<Badge type={field.type} />
			<span class="shrink-0 text-[10px] leading-none" aria-hidden="true">
				{#if sortParam === field.key}
					<span class="text-[var(--brand)]">▲</span>
				{:else if sortParam === `-${field.key}`}
					<span class="text-[var(--brand)]">▼</span>
				{:else}
					<span class="opacity-40">⇅</span>
				{/if}
			</span>
		</button>
	{:else}
		<div class="flex items-center gap-2">
			<span>{field.label || field.key}</span>
			<Badge type={field.type} />
		</div>
	{/if}
{/snippet}

{#snippet fieldCell(props: { field: Field; value: unknown })}
	{#if props.field.type === 'image' && props.value}
		{@const imgPath = Array.isArray(props.value) ? (props.value as string[])[0] : props.value}
		{#if imgPath}
			<img
				src={getFileUrl(imgPath as string)}
				alt={props.field.label}
				class="h-8 w-8 rounded-md border border-[var(--border)] object-cover"
			/>
		{:else}
			<span class="text-xs text-[var(--text-muted)]">—</span>
		{/if}
	{:else if props.field.type === 'daterange' && props.value && typeof props.value === 'object'}
		{@const r = props.value as { start?: string; end?: string }}
		<span class="inline-flex items-center gap-1.5 text-xs">
			<span>{r.start || '—'}</span>
			<span class="text-[var(--text-muted)]">→</span>
			{#if r.end === 'now'}
				<Badge variant="success">Present</Badge>
			{:else}
				<span>{r.end || '—'}</span>
			{/if}
		</span>
	{:else if props.field.type === 'bool' || props.field.type === 'toggle'}
		<Badge variant={props.value ? 'success' : 'default'}>
			{props.value ? 'Yes' : 'No'}
		</Badge>
	{:else if props.field.type === 'richtext' && typeof props.value === 'string'}
		<span class="block max-w-xs truncate text-[var(--text-secondary)]">
			{props.value.replace(/<[^>]*>/g, ' ').replace(/\s+/g, ' ').trim() || '—'}
		</span>
	{:else}
		<span class="block max-w-xs truncate">{formatValue(props.value)}</span>
	{/if}
{/snippet}

{#snippet actionsCell(id: string)}
	<div class="flex items-center justify-end gap-1">
		{#if canUpdate}
			<a
				href="/content/{collectionSlug}/{id}"
				class="flex h-8 w-8 items-center justify-center rounded-lg text-[var(--text-muted)] transition-colors hover:bg-[var(--brand-light)] hover:text-[var(--brand)]"
				title="Edit record"
				aria-label="Edit record"
			>
				<Icon name="edit" size={14} />
			</a>
		{/if}
		{#if canDelete}
			<button
				type="button"
				onclick={() => (deleteTarget = id)}
				class="flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg text-[var(--text-muted)] transition-colors hover:bg-[var(--danger-bg)] hover:text-[var(--danger)]"
				title="Delete record"
				aria-label="Delete record"
			>
				<Icon name="trash" size={14} />
			</button>
		{/if}
		{#if !canUpdate && !canDelete}
			<span class="text-xs text-[var(--text-muted)]">Read only</span>
		{/if}
	</div>
{/snippet}

{#if records.length === 0 && !loading}
	<EmptyState
		icon="file"
		title="No records yet"
		description="Create the first record for this collection."
	>
		<Button href="/content/{collectionSlug}/new" variant="primary" size="sm">
			<Icon name="plus" size={14} />
			New Record
		</Button>
	</EmptyState>
{:else}
	<div class="card overflow-hidden">
		<div class="overflow-x-auto">
			<table {...vm.current.tableAttrs} class="w-full border-collapse text-sm">
				<thead {...vm.current.tableHeadAttrs}>
					{#each vm.current.headerRows as headerRow (headerRow.id)}
						<tr class="border-b border-[var(--border)] bg-[var(--surface-alt)]">
							{#each headerRow.cells as cell (cell.id)}
								<th
									class="px-3 py-3 text-[11px] font-semibold tracking-wider text-[var(--text-muted)] uppercase whitespace-nowrap sm:px-4 {cell.id === '_actions'
										? 'sticky right-0 z-10 border-l border-[var(--border)] bg-[var(--surface-alt)] text-right shadow-[-6px_0_12px_-6px_rgba(0,0,0,0.08)]'
										: 'text-left'}"
								>
									<Render of={cell.render()} />
								</th>
							{/each}
						</tr>
					{/each}
				</thead>
				<tbody {...vm.current.tableBodyAttrs}>
					{#each vm.current.pageRows as row (row.id)}
						<tr
							class="group border-b border-[var(--border)] transition-colors last:border-0 hover:bg-[var(--surface-alt)]"
						>
							{#each row.cells as cell (cell.id)}
								<td
									class="px-3 py-3 text-[var(--text-primary)] sm:px-4 {cell.id === '_actions'
										? 'sticky right-0 z-10 border-l border-[var(--border)] bg-[var(--surface)] text-right shadow-[-6px_0_12px_-6px_rgba(0,0,0,0.08)] transition-colors group-hover:bg-[var(--surface-alt)]'
										: 'whitespace-nowrap'}"
								>
									<Render of={cell.render()} />
								</td>
							{/each}
						</tr>
					{/each}
				</tbody>
			</table>
		</div>

		<!-- Footer -->
		<div
			class="flex flex-wrap items-center justify-between gap-2 border-t border-[var(--border)] bg-[var(--surface-alt)] px-3 py-2.5 text-xs text-[var(--text-muted)] sm:px-4"
		>
			<span>
				{totalCount ?? records.length} record{(totalCount ?? records.length) !== 1 ? 's' : ''} total
			</span>
			{#if fields.length > 8}
				<span>{fields.length - displayFields.length} columns hidden</span>
			{/if}
		</div>
	</div>
{/if}

<ConfirmDialog
	open={!!deleteTarget}
	title="Delete record"
	message="This will permanently delete this record. This action cannot be undone."
	confirmLabel="Delete"
	loading={deleteLoading}
	onconfirm={handleDelete}
	oncancel={() => (deleteTarget = null)}
/>
