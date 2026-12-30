<script lang="ts">
	import { Tabs } from 'melt/builders';
	import { collectionsStore } from '$lib/stores/collections';
	import { collectionsApi } from '$lib/api/collections';
	import { auth } from '$lib/stores/auth';
	import { toast } from '$lib/stores/toast';
	import CollectionList from '$lib/features/collections/CollectionList.svelte';
	import { Badge, Button, Icon, Input, PageHeader, Spinner } from '$lib/shared';

	let collections = $derived($collectionsStore);
	let loading = $state(true);
	let search = $state('');
	let selectedGroup = $state<string>('__all__');
	let viewMode = $state<'grid' | 'table'>('grid');

	const viewTabs = new Tabs<'grid' | 'table'>({
		value: () => viewMode,
		onValueChange: (v) => (viewMode = v)
	});

	$effect(() => {
		collectionsStore.load(true).then(() => (loading = false));
	});

	let groupSummaries = $derived.by(() => {
		const counts = new Map<string, number>();
		for (const c of collections) {
			const g = c.group?.trim() || 'General';
			counts.set(g, (counts.get(g) ?? 0) + 1);
		}
		return Array.from(counts.entries()).sort(([a], [b]) => {
			if (a === 'General') return 1;
			if (b === 'General') return -1;
			return a.localeCompare(b);
		});
	});

	let hasNamedGroups = $derived(
		groupSummaries.length > 1 || (groupSummaries.length === 1 && groupSummaries[0][0] !== 'General')
	);

	let filteredCollections = $derived.by(() => {
		const q = search.trim().toLowerCase();
		return collections.filter((c) => {
			const g = c.group?.trim() || 'General';
			if (selectedGroup !== '__all__' && g !== selectedGroup) return false;
			if (!q) return true;
			return (
				c.name.toLowerCase().includes(q) ||
				c.slug.toLowerCase().includes(q) ||
				(c.group ?? '').toLowerCase().includes(q) ||
				(c.description ?? '').toLowerCase().includes(q)
			);
		});
	});

	async function handleDelete(slug: string) {
		try {
			await collectionsApi.delete(slug);
			collectionsStore.removeLocal(slug);
			toast.success(`Collection "${slug}" deleted`);
		} catch (err: any) {
			toast.error(err.message ?? 'Failed to delete collection');
		}
	}
</script>

<svelte:head>
	<title>Collections | GoHeadless CMS</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<PageHeader
		title="Collections"
		description="Manage content schemas, fields, and API access policies."
	>
		{#snippet actions()}
			{#if $auth.user?.is_initial_admin}
				<Button variant="outline" size="sm" href="/admin/templates">
					<Icon name="layers" size={15} />
					Templates
				</Button>
			{/if}
			<Button variant="primary" size="sm" href="/collections/new">
				<Icon name="plus" size={16} />
				New Collection
			</Button>
		{/snippet}
	</PageHeader>

	{#if !loading && collections.length > 0}
		<div class="flex flex-wrap items-center justify-between gap-3">
			<div class="relative w-full max-w-xs">
				<Icon
					name="search"
					size={15}
					class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-[var(--text-muted)]"
				/>
				<Input bind:value={search} placeholder="Search collections…" inputClass="pl-9" />
			</div>

			<div
				{...viewTabs.triggerList}
				class="inline-flex items-center gap-1 rounded-lg border border-[var(--border)] bg-[var(--surface-alt)] p-1"
			>
				<button
					{...viewTabs.getTrigger('grid')}
					type="button"
					class="inline-flex cursor-pointer items-center gap-1.5 rounded-md px-2.5 py-1 text-xs font-medium transition-colors {viewTabs.value === 'grid'
						? 'bg-[var(--surface)] text-[var(--text-primary)] shadow-xs'
						: 'text-[var(--text-muted)] hover:text-[var(--text-primary)]'}"
				>
					<Icon name="dashboard" size={13} />
					Cards
				</button>
				<button
					{...viewTabs.getTrigger('table')}
					type="button"
					class="inline-flex cursor-pointer items-center gap-1.5 rounded-md px-2.5 py-1 text-xs font-medium transition-colors {viewTabs.value === 'table'
						? 'bg-[var(--surface)] text-[var(--text-primary)] shadow-xs'
						: 'text-[var(--text-muted)] hover:text-[var(--text-primary)]'}"
				>
					<Icon name="layers" size={13} />
					Table
				</button>
			</div>
		</div>

		{#if hasNamedGroups}
			<div class="flex flex-wrap items-center gap-2">
				<button
					type="button"
					onclick={() => (selectedGroup = '__all__')}
					class="inline-flex cursor-pointer items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-medium transition-colors {selectedGroup === '__all__'
						? 'border-[var(--brand)] bg-[var(--brand-light)] text-[var(--brand)]'
						: 'border-[var(--border)] bg-[var(--surface)] text-[var(--text-secondary)] hover:bg-[var(--surface-alt)]'}"
				>
					<span>All</span>
					<span class="opacity-70">{collections.length}</span>
				</button>
				{#each groupSummaries as [groupName, count] (groupName)}
					<button
						type="button"
						onclick={() => (selectedGroup = groupName)}
						class="inline-flex cursor-pointer items-center gap-1.5 rounded-full border px-3 py-1 text-xs font-medium transition-colors {selectedGroup === groupName
							? 'border-[var(--brand)] bg-[var(--brand-light)] text-[var(--brand)]'
							: 'border-[var(--border)] bg-[var(--surface)] text-[var(--text-secondary)] hover:bg-[var(--surface-alt)]'}"
					>
						<span>{groupName}</span>
						<span class="opacity-70">{count}</span>
					</button>
				{/each}
			</div>
		{/if}
	{/if}

	{#if loading}
		<div class="card flex flex-col items-center justify-center gap-3 py-16">
			<Spinner size="lg" />
			<p class="text-sm text-[var(--text-muted)]">Loading collections…</p>
		</div>
	{:else}
		<CollectionList
			collections={filteredCollections}
			{viewMode}
			searchQuery={search}
			onClearSearch={() => {
				search = '';
				selectedGroup = '__all__';
			}}
			ondelete={handleDelete}
		/>
	{/if}
</div>
