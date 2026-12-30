<script lang="ts">
	import type { PageData } from './$types';
	import { goto } from '$app/navigation';
	import { collectionsStore } from '$lib/stores/collections';
	import { collectionsApi } from '$lib/api/collections';
	import CollectionForm from '$lib/features/collections/CollectionForm.svelte';
	import { Button, EmptyState, Icon, PageHeader, Spinner } from '$lib/shared';
	import type { Collection } from '$lib/types/collection';
	import { toast } from '$lib/stores/toast';

	interface Props {
		data: PageData;
	}

	let { data }: Props = $props();

	let collection = $derived($collectionsStore.find((c) => c.slug === data.slug));
	let loading = $state(false);
	let fetching = $state(true);

	$effect(() => {
		if (collection) {
			fetching = false;
			return;
		}
		collectionsStore.load().finally(() => {
			fetching = false;
		});
	});

	async function handleSubmit(payload: Omit<Collection, 'id'>) {
		loading = true;
		try {
			const updated = await collectionsApi.update(data.slug, payload);
			collectionsStore.updateLocal(data.slug, updated);
			toast.success('Collection updated successfully');
			goto('/collections');
		} catch (err: any) {
			toast.error(err.message || 'Failed to update collection');
		} finally {
			loading = false;
		}
	}
</script>

<svelte:head>
	<title>Edit {collection?.name || data.slug} | GoHeadless CMS</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-5xl flex-col gap-6">
	<div>
		<Button href="/collections" variant="ghost" size="sm">
			<Icon name="chevron-left" size={15} />
			Back to Collections
		</Button>
	</div>

	<PageHeader
		title={collection ? `Edit ${collection.name}` : 'Edit Collection'}
		description="Update fields, validation rules, and access control for /{data.slug}."
	>
		{#snippet actions()}
			{#if collection}
				<Button href="/content/{data.slug}" variant="outline" size="sm">
					View Content
					<Icon name="arrow-right" size={14} />
				</Button>
			{/if}
		{/snippet}
	</PageHeader>

	{#if fetching && !collection}
		<div class="card flex flex-col items-center justify-center gap-3 py-20">
			<Spinner size="lg" />
			<p class="text-sm text-[var(--text-muted)]">Loading collection schema…</p>
		</div>
	{:else if !collection}
		<EmptyState
			icon="collections"
			title="Collection not found"
			description="Could not find a collection with slug &quot;{data.slug}&quot;."
		>
			<Button href="/collections" variant="outline" size="sm">Return to Collections</Button>
		</EmptyState>
	{:else}
		<CollectionForm initial={collection} isEditMode={true} {loading} onsubmit={handleSubmit} />
	{/if}
</div>
