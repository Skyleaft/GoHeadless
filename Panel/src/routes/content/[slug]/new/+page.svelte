<script lang="ts">
	import { goto } from '$app/navigation';
	import { contentApi } from '$lib/api/content';
	import { toast } from '$lib/stores/toast';
	import RecordForm from '$lib/features/content/RecordForm.svelte';
	import { Badge, Button, EmptyState, Icon, PageHeader } from '$lib/shared';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	let slug = $derived(data.slug);
	let collection = $derived(data.collection);
	let saving = $state(false);

	async function handleSubmit(formData: Record<string, unknown>) {
		saving = true;
		try {
			await contentApi.create(slug, formData);
			toast.success('Record created successfully!');
			goto(`/content/${slug}`);
		} catch (err: any) {
			toast.error(err.message ?? 'Failed to create record');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>New Record — {collection?.name ?? slug} | GoHeadless CMS</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-4xl flex-col gap-6">
	<div>
		<Button href="/content/{slug}" variant="ghost" size="sm">
			<Icon name="chevron-left" size={15} />
			Back to {collection?.name ?? slug}
		</Button>
	</div>

	{#if !collection}
		<EmptyState
			icon="collections"
			title="Collection not found"
			description="Could not find a collection with slug &quot;{slug}&quot;."
		>
			<Button href="/collections" variant="outline" size="sm">Return to Collections</Button>
		</EmptyState>
	{:else}
		<PageHeader
			title="New Record"
			description="Create a new entry in the {collection.name} collection."
		>
			{#snippet actions()}
				<Badge variant="default">/{slug}</Badge>
				<Button href="/collections/{slug}/edit" variant="outline" size="sm">
					<Icon name="edit" size={14} />
					Edit Schema
				</Button>
			{/snippet}
		</PageHeader>

		<RecordForm
			fields={collection.fields}
			collectionSlug={slug}
			loading={saving}
			onsubmit={handleSubmit}
		/>
	{/if}
</div>
