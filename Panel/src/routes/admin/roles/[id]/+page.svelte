<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import {
		createTable,
		createSnippetRender,
		Render
	} from '@humanspeak/svelte-headless-table';
	import { adminApi, type Role } from '$lib/api/admin';
	import { collectionsApi } from '$lib/api/collections';
	import { toast } from '$lib/stores/toast';
	import type { Collection } from '$lib/types/collection';
	import {
		Badge,
		Button,
		Card,
		EmptyState,
		Icon,
		Input,
		PageHeader,
		Spinner
	} from '$lib/shared';

	let role = $state<Role | null>(null);
	let collections = $state<Collection[]>([]);
	let loading = $state(true);
	let saving = $state(false);
	let initialRoleName = $state('');
	let search = $state('');

	const actions = ['create', 'read', 'update', 'delete'] as const;
	type Action = (typeof actions)[number];

	onMount(async () => {
		const id = page.params.id;
		try {
			const [r, colls] = await Promise.all([
				adminApi.getRoles().then((list) => list.find((x) => x.id === id)),
				collectionsApi.list()
			]);
			if (r) {
				role = JSON.parse(JSON.stringify(r));
				initialRoleName = role?.name ?? '';
			}
			collections = colls;
		} catch (err: any) {
			toast.error(err.message || 'Failed to load role details');
		} finally {
			loading = false;
		}
	});

	function hasPermission(collSlug: string, action: Action): boolean {
		if (!role) return false;
		const perm = role.permissions?.find((p) => p.collection_slug === collSlug);
		return perm?.actions.includes(action) ?? false;
	}

	function togglePermission(collSlug: string, action: Action) {
		if (!role) return;
		const current = role.permissions ? [...role.permissions] : [];
		const idx = current.findIndex((p) => p.collection_slug === collSlug);

		if (idx === -1) {
			current.push({ collection_slug: collSlug, actions: [action] });
		} else {
			const perm = { ...current[idx], actions: [...current[idx].actions] };
			if (perm.actions.includes(action)) {
				perm.actions = perm.actions.filter((a) => a !== action);
			} else {
				perm.actions.push(action);
			}
			if (perm.actions.length === 0) {
				current.splice(idx, 1);
			} else {
				current[idx] = perm;
			}
		}
		role.permissions = current;
	}

	function hasAllForCollection(collSlug: string): boolean {
		return actions.every((a) => hasPermission(collSlug, a));
	}

	function toggleAllForCollection(collSlug: string) {
		if (!role) return;
		const grantAll = !hasAllForCollection(collSlug);
		const current = (role.permissions ?? []).filter((p) => p.collection_slug !== collSlug);
		if (grantAll) {
			current.push({ collection_slug: collSlug, actions: [...actions] });
		}
		role.permissions = current;
	}

	function setAllPermissions(grant: boolean) {
		if (!role) return;
		if (!grant) {
			role.permissions = [];
			return;
		}
		role.permissions = collections.map((c) => ({
			collection_slug: c.slug,
			actions: [...actions]
		}));
	}

	let totalGranted = $derived(
		(role?.permissions ?? []).reduce((sum, p) => sum + p.actions.length, 0)
	);
	let totalPossible = $derived(collections.length * actions.length);

	let filteredCollections = $derived.by(() => {
		const q = search.trim().toLowerCase();
		if (!q) return collections;
		return collections.filter(
			(c) => c.name.toLowerCase().includes(q) || c.slug.toLowerCase().includes(q)
		);
	});

	const table = createTable<Collection>(() => filteredCollections);

	let columns = $derived([
		table.display({
			id: 'collection',
			header: 'Collection',
			cell: ({ row }) =>
				createSnippetRender(collectionCell, row.isData() ? row.original : null)
		}),
		...actions.map((action) =>
			table.display({
				id: action,
				header: action.charAt(0).toUpperCase() + action.slice(1),
				cell: ({ row }) =>
					createSnippetRender(permToggleCell, {
						collSlug: row.isData() ? row.original.slug : '',
						action
					})
			})
		),
		table.display({
			id: 'all',
			header: 'All',
			cell: ({ row }) =>
				createSnippetRender(allCell, row.isData() ? row.original.slug : '')
		})
	]);

	let vm = $derived(
		table.createViewModel(columns, {
			rowDataId: (c) => c.slug,
			reuseKey: 'role-permissions-matrix'
		})
	);

	async function handleSave() {
		if (!role?.id) return;
		if (!role.name.trim()) {
			toast.error('Role name is required');
			return;
		}
		saving = true;
		try {
			await adminApi.updateRole(role.id, {
				...role,
				name: role.name.trim(),
				description: (role.description ?? '').trim()
			});
			initialRoleName = role.name.trim();
			toast.success('Role permissions saved');
		} catch (err: any) {
			toast.error(err.message || 'Failed to update role');
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head>
	<title>{initialRoleName || 'Role'} | GoHeadless CMS</title>
</svelte:head>

{#snippet collectionCell(coll: Collection | null)}
	{#if coll}
		<div class="flex items-center gap-3">
			<div
				class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-[var(--brand-light)] text-xs font-semibold text-[var(--brand)]"
			>
				{coll.name[0]?.toUpperCase() ?? 'C'}
			</div>
			<div class="min-w-0">
				<p class="truncate font-medium text-[var(--text-primary)]">{coll.name}</p>
				<p class="truncate font-mono text-[11px] text-[var(--text-muted)]">{coll.slug}</p>
			</div>
		</div>
	{/if}
{/snippet}

{#snippet permToggleCell(props: { collSlug: string; action: Action })}
	{@const enabled = hasPermission(props.collSlug, props.action)}
	<div class="flex justify-center">
		<button
			type="button"
			data-melt-toggle-trigger=""
			aria-pressed={enabled}
			onclick={() => togglePermission(props.collSlug, props.action)}
			title="{enabled ? 'Revoke' : 'Grant'} {props.action} on {props.collSlug}"
			class="flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg border transition-all active:scale-95 {enabled
				? 'border-[var(--brand)] bg-[var(--brand)] text-white shadow-xs'
				: 'border-[var(--border)] bg-[var(--surface)] text-transparent hover:border-[var(--brand)]/50 hover:bg-[var(--surface-alt)]'}"
		>
			<Icon name="check" size={14} strokeWidth={2.5} />
		</button>
	</div>
{/snippet}

{#snippet allCell(collSlug: string)}
	{@const allOn = hasAllForCollection(collSlug)}
	<div class="flex justify-center">
		<button
			type="button"
			onclick={() => toggleAllForCollection(collSlug)}
			class="cursor-pointer rounded-md border px-2 py-1 text-[11px] font-medium transition-colors {allOn
				? 'border-[var(--brand)]/30 bg-[var(--brand-light)] text-[var(--brand)]'
				: 'border-[var(--border)] bg-[var(--surface)] text-[var(--text-muted)] hover:border-[var(--border-strong)] hover:text-[var(--text-primary)]'}"
		>
			{allOn ? 'Clear' : 'All'}
		</button>
	</div>
{/snippet}

<div class="flex flex-col gap-6">
	<div class="flex flex-col gap-4">
		<div>
			<Button href="/admin/roles" variant="ghost" size="sm">
				<Icon name="chevron-left" size={15} />
				Back to Roles
			</Button>
		</div>

		<PageHeader
			title={loading ? 'Loading role…' : (initialRoleName || 'Role Details')}
			description="Edit role metadata and configure collection-level CRUD permissions."
		>
			{#snippet actions()}
				{#if role}
					<Badge variant={totalGranted > 0 ? 'brand' : 'default'}>
						{totalGranted} / {totalPossible} granted
					</Badge>
					<Button variant="primary" onclick={handleSave} loading={saving} disabled={loading}>
						<Icon name="check" size={15} />
						Save Changes
					</Button>
				{/if}
			{/snippet}
		</PageHeader>
	</div>

	{#if loading}
		<div class="card flex flex-col items-center justify-center gap-3 py-20">
			<Spinner size="lg" />
			<p class="text-sm text-[var(--text-muted)]">Loading role permissions…</p>
		</div>
	{:else if !role}
		<EmptyState
			icon="shield"
			title="Role not found"
			description="The requested role does not exist or may have been deleted."
		>
			<Button href="/admin/roles" variant="outline" size="sm">Return to Roles</Button>
		</EmptyState>
	{:else}
		<div class="grid grid-cols-1 items-start gap-6 lg:grid-cols-12">
			<!-- Role Metadata -->
			<div class="flex flex-col gap-4 lg:col-span-4">
				<Card padding="md">
					{#snippet header()}
						<h2 class="text-sm font-semibold text-[var(--text-primary)]">Role Details</h2>
					{/snippet}
					<div class="flex flex-col gap-4">
						<Input
							id="roleName"
							label="Role Name"
							bind:value={role.name}
							required
							placeholder="e.g. Content Editor"
						/>
						<div class="flex flex-col gap-1.5">
							<label for="roleDesc" class="text-xs font-medium text-[var(--text-primary)]">
								Description
							</label>
							<textarea
								id="roleDesc"
								bind:value={role.description}
								rows="4"
								placeholder="Describe what users with this role can do…"
								class="w-full resize-none rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-sm text-[var(--text-primary)] placeholder:text-[var(--text-muted)] transition-colors hover:border-[var(--border-strong)] focus:border-[var(--brand)] focus:outline-none focus:ring-2 focus:ring-[var(--brand)]/20"
							></textarea>
						</div>
					</div>
				</Card>

				<Card padding="md" class="border-[var(--brand)]/20 bg-[var(--brand-subtle)]">
					<div class="flex items-start gap-3">
						<div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-[var(--brand-light)] text-[var(--brand)]">
							<Icon name="info" size={16} />
						</div>
						<div>
							<h3 class="text-xs font-semibold text-[var(--text-primary)]">API Enforcement</h3>
							<p class="mt-1 text-xs leading-relaxed text-[var(--text-secondary)]">
								Permissions configured here are enforced automatically by the Go RBAC middleware on every collection endpoint.
							</p>
						</div>
					</div>
				</Card>
			</div>

			<!-- Permission Matrix -->
			<div class="flex flex-col gap-4 lg:col-span-8">
				<div class="card overflow-hidden">
					<div class="flex flex-wrap items-center justify-between gap-3 border-b border-[var(--border)] px-5 py-4">
						<div>
							<h2 class="text-sm font-semibold text-[var(--text-primary)]">Permissions</h2>
							<p class="text-xs text-[var(--text-muted)]">
								Toggle CRUD actions per collection
							</p>
						</div>
						<div class="flex flex-wrap items-center gap-2">
							{#if collections.length > 0}
								<div class="relative w-44">
									<Icon
										name="search"
										size={14}
										class="pointer-events-none absolute top-1/2 left-2.5 -translate-y-1/2 text-[var(--text-muted)]"
									/>
									<Input
										bind:value={search}
										placeholder="Filter…"
										inputClass="h-8 pl-8 text-xs"
									/>
								</div>
								<Button variant="outline" size="sm" onclick={() => setAllPermissions(true)}>
									Grant All
								</Button>
								<Button variant="ghost" size="sm" onclick={() => setAllPermissions(false)}>
									Revoke All
								</Button>
							{/if}
						</div>
					</div>

					{#if filteredCollections.length === 0}
						<div class="p-8">
							<EmptyState
								icon="collections"
								title={search ? 'No matching collections' : 'No collections yet'}
								description={search
									? `No collections match "${search}".`
									: 'Create a collection first to configure role permissions.'}
							>
								{#if search}
									<Button variant="outline" size="sm" onclick={() => (search = '')}>
										Clear filter
									</Button>
								{:else}
									<Button href="/collections/new" variant="primary" size="sm">
										<Icon name="plus" size={14} />
										New Collection
									</Button>
								{/if}
							</EmptyState>
						</div>
					{:else}
						<div class="overflow-x-auto">
							<table {...vm.current.tableAttrs} class="w-full border-collapse text-sm">
								<thead {...vm.current.tableHeadAttrs}>
									{#each vm.current.headerRows as headerRow (headerRow.id)}
										<tr class="border-b border-[var(--border)] bg-[var(--surface-alt)]">
											{#each headerRow.cells as cell (cell.id)}
												<th
													class="px-4 py-3 text-[11px] font-semibold tracking-wider text-[var(--text-muted)] uppercase whitespace-nowrap {cell.id === 'collection'
														? 'text-left'
														: 'text-center'}"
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
												<td class="px-4 py-3">
													<Render of={cell.render()} />
												</td>
											{/each}
										</tr>
									{/each}
								</tbody>
							</table>
						</div>
					{/if}
				</div>
			</div>
		</div>
	{/if}
</div>
