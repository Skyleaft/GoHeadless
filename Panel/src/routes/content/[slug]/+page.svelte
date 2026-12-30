<script lang="ts">
	import { goto, invalidateAll } from '$app/navigation';
	import { page } from '$app/stores';
	import { contentApi } from '$lib/api/content';
	import { toast } from '$lib/stores/toast';
	import { auth } from '$lib/stores/auth';
	import ContentFilterSidebar from '$lib/features/content/ContentFilterSidebar.svelte';
	import RecordTable from '$lib/features/content/RecordTable.svelte';
	import { Badge, Button, EmptyState, Icon, Input, PageHeader } from '$lib/shared';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	let slug = $derived(data.slug);
	let collection = $derived(data.collection);

	let records = $derived(data.records);
	let total = $derived(data.total);
	let pageNum = $derived(data.page);
	let limitNum = $derived(data.limit);

	let filterOpen = $state(false);
	let searchDraft = $state('');

	$effect(() => {
		searchDraft = $page.url.searchParams.get('search') ?? '';
	});

	let activeFilterCount = $derived.by(() => {
		let count = 0;
		for (const key of $page.url.searchParams.keys()) {
			if (!['page', 'limit', 'search', 'sort'].includes(key)) count++;
		}
		return count;
	});

	let searchTimer: ReturnType<typeof setTimeout> | null = null;

	function onSearchInput() {
		if (searchTimer) clearTimeout(searchTimer);
		searchTimer = setTimeout(() => {
			const u = new URL($page.url);
			const t = searchDraft.trim();
			if (t) u.searchParams.set('search', t);
			else u.searchParams.delete('search');
			u.searchParams.set('page', '1');
			goto(u.pathname + u.search, { replaceState: true, noScroll: true });
		}, 300);
	}

	function clearSearch() {
		searchDraft = '';
		const u = new URL($page.url);
		u.searchParams.delete('search');
		u.searchParams.set('page', '1');
		goto(u.pathname + u.search, { replaceState: true, noScroll: true });
	}

	function navigateWithQuery(pathWithSearch: string) {
		goto(pathWithSearch);
	}

	function onSortClick(fieldKey: string) {
		const u = new URL($page.url);
		const cur = u.searchParams.get('sort');
		if (cur === fieldKey) u.searchParams.set('sort', `-${fieldKey}`);
		else if (cur === `-${fieldKey}`) u.searchParams.delete('sort');
		else u.searchParams.set('sort', fieldKey);
		u.searchParams.set('page', '1');
		goto(u.pathname + u.search, { keepFocus: true, noScroll: true });
	}

	let sortParam = $derived($page.url.searchParams.get('sort'));
	let totalPages = $derived(Math.max(1, Math.ceil(total / limitNum)));

	function goPage(next: number) {
		const u = new URL($page.url);
		u.searchParams.set('page', String(next));
		goto(u.pathname + u.search, { keepFocus: true, noScroll: true });
	}

	let permissions = $derived(() => {
		if (!$auth.user) return { create: false, read: false, update: false, delete: false };
		if ($auth.user.is_initial_admin)
			return { create: true, read: true, update: true, delete: true };

		const access = collection?.access;
		if (!access) return { create: true, read: true, update: true, delete: true };

		const roleId = $auth.user.role_id;
		const check = (action: 'create' | 'read' | 'update' | 'delete') => {
			const roles = access.crud_policy?.[action] ?? [];
			return roles.length === 0 || roles.includes(roleId) || roles.includes('Admin');
		};

		return {
			create: check('create'),
			read: check('read'),
			update: check('update'),
			delete: check('delete')
		};
	});

	async function handleDelete(id: string) {
		try {
			await contentApi.delete(slug, id);
			await invalidateAll();
			toast.success('Record deleted');
		} catch (err: any) {
			toast.error(err.message ?? 'Failed to delete record');
		}
	}
</script>

<svelte:head>
	<title>{collection?.name ?? slug} | GoHeadless CMS</title>
</svelte:head>

{#if !collection}
	<EmptyState
		icon="collections"
		title="Collection not found"
		description="Could not find a collection with slug &quot;{slug}&quot;."
	>
		<Button href="/collections" variant="outline" size="sm">Return to Collections</Button>
	</EmptyState>
{:else}
	<div class="flex flex-col gap-6">
		<PageHeader
			title={collection.name}
			description="Browse, filter, and manage records for /{collection.slug}."
		>
			{#snippet actions()}
				<Badge variant="default">
					{total} record{total !== 1 ? 's' : ''}
				</Badge>
				<Button href="/collections/{slug}/edit" variant="outline" size="sm">
					<Icon name="edit" size={14} />
					Edit Schema
				</Button>
				{#if permissions().create}
					<Button href="/content/{slug}/new" variant="primary" size="sm">
						<Icon name="plus" size={15} />
						New Record
					</Button>
				{/if}
			{/snippet}
		</PageHeader>

		<!-- Toolbar -->
		<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
			<div class="relative w-full sm:max-w-sm">
				<Icon
					name="search"
					size={15}
					class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-[var(--text-muted)]"
				/>
				<Input
					placeholder="Search searchable fields…"
					bind:value={searchDraft}
					oninput={onSearchInput}
					inputClass="pl-9 {searchDraft ? 'pr-8' : ''}"
				/>
				{#if searchDraft}
					<button
						type="button"
						onclick={clearSearch}
						aria-label="Clear search"
						class="absolute top-1/2 right-2.5 -translate-y-1/2 cursor-pointer rounded p-0.5 text-[var(--text-muted)] hover:text-[var(--text-primary)]"
					>
						<Icon name="x" size={13} />
					</button>
				{/if}
			</div>

			<div class="flex items-center gap-2">
				{#if sortParam}
					<Button
						variant="ghost"
						size="sm"
						onclick={() => {
							const u = new URL($page.url);
							u.searchParams.delete('sort');
							goto(u.pathname + u.search, { keepFocus: true, noScroll: true });
						}}
					>
						<Icon name="x" size={13} />
						Clear sort
					</Button>
				{/if}
				<Button variant="outline" size="sm" onclick={() => (filterOpen = true)}>
					<Icon name="layers" size={14} />
					<span>Filters</span>
					{#if activeFilterCount > 0}
						<Badge variant="brand">{activeFilterCount}</Badge>
					{/if}
				</Button>
			</div>
		</div>

		<RecordTable
			fields={collection.fields}
			{records}
			collectionSlug={slug}
			ondelete={handleDelete}
			canUpdate={permissions().update}
			canDelete={permissions().delete}
			{sortParam}
			{onSortClick}
			totalCount={total}
		/>

		{#if totalPages > 1}
			<div class="flex flex-wrap items-center justify-between gap-3 text-sm text-[var(--text-muted)]">
				<span class="text-xs">
					Page <strong class="text-[var(--text-primary)]">{pageNum}</strong> of
					<strong class="text-[var(--text-primary)]">{totalPages}</strong>
				</span>
				<div class="flex items-center gap-2">
					<Button
						variant="outline"
						size="sm"
						disabled={pageNum <= 1}
						onclick={() => goPage(pageNum - 1)}
					>
						<Icon name="chevron-left" size={14} />
						Previous
					</Button>
					<Button
						variant="outline"
						size="sm"
						disabled={pageNum >= totalPages}
						onclick={() => goPage(pageNum + 1)}
					>
						Next
						<Icon name="chevron-right" size={14} />
					</Button>
				</div>
			</div>
		{/if}
	</div>

	<ContentFilterSidebar
		open={filterOpen}
		fields={collection.fields}
		onclose={() => (filterOpen = false)}
		currentUrl={$page.url}
		navigate={navigateWithQuery}
	/>
{/if}
