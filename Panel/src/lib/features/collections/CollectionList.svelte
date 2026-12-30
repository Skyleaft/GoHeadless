<script lang="ts">
	import { flip } from 'svelte/animate';
	import { fade, scale } from 'svelte/transition';
	import {
		createTable,
		createSnippetRender,
		Render
	} from '@humanspeak/svelte-headless-table';
	import type { Collection } from '$lib/types/collection';
	import {
		Badge,
		Button,
		Card,
		ConfirmDialog,
		EmptyState,
		Icon,
		MOTION
	} from '$lib/shared';

	interface Props {
		collections: Collection[];
		viewMode?: 'grid' | 'table';
		searchQuery?: string;
		onClearSearch?: () => void;
		ondelete?: (slug: string) => void;
		loading?: boolean;
	}

	let {
		collections,
		viewMode = 'grid',
		searchQuery = '',
		onClearSearch,
		ondelete,
		loading = false
	}: Props = $props();

	let deleteTarget = $state<string | null>(null);
	let deleteLoading = $state(false);

	function confirmDelete(slug: string) {
		deleteTarget = slug;
	}

	async function handleDelete() {
		if (!deleteTarget) return;
		deleteLoading = true;
		await ondelete?.(deleteTarget);
		deleteLoading = false;
		deleteTarget = null;
	}

	const table = createTable<Collection>(() => collections);

	let groupedCollections = $derived.by(() => {
		const map = new Map<string, Collection[]>();
		for (const col of collections) {
			const g = col.group?.trim() || 'General';
			const arr = map.get(g) ?? [];
			arr.push(col);
			map.set(g, arr);
		}
		return Array.from(map.entries()).sort(([a], [b]) => {
			if (a === 'General') return 1;
			if (b === 'General') return -1;
			return a.localeCompare(b);
		});
	});

	let showGroupHeaders = $derived(
		groupedCollections.length > 1 ||
			(groupedCollections.length === 1 && groupedCollections[0][0] !== 'General')
	);

	let columns = $derived([
		table.display({
			id: 'collection',
			header: 'Collection',
			cell: ({ row }) =>
				createSnippetRender(collectionCell, row.isData() ? row.original : null)
		}),
		table.column({
			id: 'group',
			header: 'Group',
			accessor: (c) => c.group?.trim() || 'General',
			cell: ({ value }) => createSnippetRender(groupCell, String(value ?? 'General'))
		}),
		table.column({
			id: 'fields',
			header: 'Fields',
			accessor: (c) => c.fields.length,
			cell: ({ value }) => createSnippetRender(fieldsCountCell, Number(value ?? 0))
		}),
		table.column({
			id: 'access',
			header: 'Access',
			accessor: (c) => Boolean(c.access?.is_public),
			cell: ({ value }) => createSnippetRender(accessCell, Boolean(value))
		}),
		table.display({
			id: 'actions',
			header: 'Actions',
			cell: ({ row }) =>
				createSnippetRender(actionsCell, row.isData() ? row.original : null)
		})
	]);

	let vm = $derived(
		table.createViewModel(columns, {
			rowDataId: (c) => c.slug,
			reuseKey: 'collections-list'
		})
	);
</script>

{#snippet collectionCell(col: Collection | null)}
	{#if col}
		<div class="flex items-center gap-3">
			<div
				class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-[var(--brand-light)] text-[var(--brand)]"
			>
				<Icon name="collections" size={16} />
			</div>
			<div class="min-w-0">
				<a
					href="/content/{col.slug}"
					class="block truncate font-medium text-[var(--text-primary)] transition-colors hover:text-[var(--brand)]"
				>
					{col.name}
				</a>
				<span class="block truncate font-mono text-[11px] text-[var(--text-muted)]">
					/{col.slug}
				</span>
			</div>
		</div>
	{/if}
{/snippet}

{#snippet groupCell(group: string)}
	<Badge variant={group === 'General' ? 'default' : 'brand'}>{group}</Badge>
{/snippet}

{#snippet fieldsCountCell(count: number)}
	<Badge variant="default">
		{count} field{count !== 1 ? 's' : ''}
	</Badge>
{/snippet}

{#snippet accessCell(isPublic: boolean)}
	<Badge variant={isPublic ? 'success' : 'default'}>
		{isPublic ? 'Public' : 'Restricted'}
	</Badge>
{/snippet}

{#snippet actionsCell(col: Collection | null)}
	{#if col}
		<div class="flex items-center justify-end gap-1">
			<Button href="/content/{col.slug}" variant="ghost" size="sm">
				Content
			</Button>
			<a
				href="/collections/{col.slug}/edit"
				class="flex h-8 w-8 items-center justify-center rounded-lg text-[var(--text-muted)] transition-colors hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)]"
				title="Edit schema"
				aria-label="Edit {col.name}"
			>
				<Icon name="edit" size={14} />
			</a>
			<button
				type="button"
				onclick={() => confirmDelete(col.slug)}
				class="flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg text-[var(--text-muted)] transition-colors hover:bg-[var(--danger-bg)] hover:text-[var(--danger)]"
				title="Delete collection"
				aria-label="Delete {col.name}"
			>
				<Icon name="trash" size={14} />
			</button>
		</div>
	{/if}
{/snippet}

{#if collections.length === 0 && !loading}
	<EmptyState
		icon="collections"
		title={searchQuery ? 'No matching collections' : 'No collections yet'}
		description={searchQuery
			? `No collections match "${searchQuery}".`
			: 'Create your first collection to start managing dynamic content.'}
	>
		{#if searchQuery && onClearSearch}
			<Button variant="outline" size="sm" onclick={onClearSearch}>Clear search</Button>
		{:else}
			<Button href="/collections/new" variant="primary" size="sm">
				<Icon name="plus" size={14} />
				New Collection
			</Button>
		{/if}
	</EmptyState>
{:else if viewMode === 'table'}
	<div in:fade={{ duration: MOTION.fast }} class="card overflow-hidden">
		<div class="overflow-x-auto">
			<table {...vm.current.tableAttrs} class="w-full border-collapse text-sm">
				<thead {...vm.current.tableHeadAttrs}>
					{#each vm.current.headerRows as headerRow (headerRow.id)}
						<tr class="border-b border-[var(--border)] bg-[var(--surface-alt)]">
							{#each headerRow.cells as cell (cell.id)}
								<th
									class="px-5 py-3 text-[11px] font-semibold tracking-wider text-[var(--text-muted)] uppercase whitespace-nowrap {cell.id === 'actions'
										? 'text-right'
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
							class="border-b border-[var(--border)] transition-colors last:border-0 hover:bg-[var(--surface-alt)]"
						>
							{#each row.cells as cell (cell.id)}
								<td
									class="px-5 py-3.5 text-[var(--text-primary)] {cell.id === 'actions'
										? 'text-right'
										: ''}"
								>
									<Render of={cell.render()} />
								</td>
							{/each}
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
		<div class="border-t border-[var(--border)] bg-[var(--surface-alt)] px-5 py-2.5 text-xs text-[var(--text-muted)]">
			{collections.length} collection{collections.length !== 1 ? 's' : ''}
		</div>
	</div>
{:else}
	<div in:fade={{ duration: MOTION.fast }} class="flex flex-col gap-8">
		{#each groupedCollections as [groupName, groupItems] (groupName)}
			<section class="flex flex-col gap-3">
				{#if showGroupHeaders}
					<div class="flex items-center gap-2 border-b border-[var(--border)] pb-2">
						<h2 class="text-sm font-semibold text-[var(--text-primary)]">{groupName}</h2>
						<Badge variant="default">{groupItems.length}</Badge>
					</div>
				{/if}

				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3">
					{#each groupItems as col (col.slug)}
						<div
							animate:flip={{ duration: MOTION.base, easing: MOTION.easeOut }}
							in:scale={{ start: 0.96, duration: MOTION.fast, easing: MOTION.easeOut }}
						>
							<Card interactive padding="md" class="flex h-full flex-col">
								<!-- Header row -->
								<div class="flex items-start justify-between gap-3">
									<div
										class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-[var(--brand-light)] text-[var(--brand)]"
									>
										<Icon name="collections" size={18} />
									</div>
									<div class="flex items-center gap-1">
										<a
											href="/collections/{col.slug}/edit"
											class="flex h-8 w-8 items-center justify-center rounded-lg text-[var(--text-muted)] transition-colors hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)]"
											title="Edit schema"
											aria-label="Edit {col.name}"
										>
											<Icon name="edit" size={14} />
										</a>
										<button
											type="button"
											onclick={() => confirmDelete(col.slug)}
											class="flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg text-[var(--text-muted)] transition-colors hover:bg-[var(--danger-bg)] hover:text-[var(--danger)]"
											title="Delete collection"
											aria-label="Delete {col.name}"
										>
											<Icon name="trash" size={14} />
										</button>
									</div>
								</div>

								<!-- Title & Slug -->
								<div class="mt-4">
									<div class="flex items-center justify-between gap-2">
										<h3 class="truncate text-base font-semibold text-[var(--text-primary)]">
											{col.name}
										</h3>
										<Badge variant={col.access?.is_public ? 'success' : 'default'}>
											{col.access?.is_public ? 'Public' : 'Restricted'}
										</Badge>
									</div>
									<div class="mt-1 flex items-center gap-2">
										<code class="rounded bg-[var(--surface-alt)] px-1.5 py-0.5 font-mono text-[11px] text-[var(--text-muted)]">
											/{col.slug}
										</code>
										<span class="text-xs text-[var(--text-muted)]">
											{col.fields.length} field{col.fields.length !== 1 ? 's' : ''}
										</span>
									</div>
									{#if col.description}
										<p class="mt-2 line-clamp-2 text-sm text-[var(--text-secondary)]">
											{col.description}
										</p>
									{/if}
								</div>

								<!-- Field types preview -->
								<div class="mt-4 flex flex-wrap gap-1.5">
									{#each col.fields.slice(0, 4) as field}
										<Badge type={field.type} />
									{/each}
									{#if col.fields.length > 4}
										<Badge variant="default">+{col.fields.length - 4}</Badge>
									{/if}
									{#if col.fields.length === 0}
										<span class="text-xs italic text-[var(--text-muted)]">No fields defined</span>
									{/if}
								</div>

								<!-- Footer -->
								<div class="mt-auto pt-4">
									<div class="border-t border-[var(--border)] pt-3">
										<Button href="/content/{col.slug}" variant="outline" size="sm" class="w-full justify-between">
											<span>Manage Content</span>
											<Icon name="arrow-right" size={14} />
										</Button>
									</div>
								</div>
							</Card>
						</div>
					{/each}
				</div>
			</section>
		{/each}
	</div>
{/if}

<ConfirmDialog
	open={!!deleteTarget}
	title="Delete collection"
	message="This will permanently delete the &quot;{deleteTarget ?? ''}&quot; collection definition. Records in this collection will NOT be removed from the database."
	confirmLabel="Delete"
	loading={deleteLoading}
	onconfirm={handleDelete}
	oncancel={() => (deleteTarget = null)}
/>
