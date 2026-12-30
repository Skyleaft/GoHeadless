<script lang="ts">
	import { onMount } from 'svelte';
	import { flip } from 'svelte/animate';
	import { fade, scale } from 'svelte/transition';
	import { Tabs } from 'melt/builders';
	import {
		createTable,
		createSnippetRender,
		Render
	} from '@humanspeak/svelte-headless-table';
	import { adminApi, type Role } from '$lib/api/admin';
	import { toast } from '$lib/stores/toast';
	import {
		Badge,
		Button,
		Card,
		ConfirmDialog,
		EmptyState,
		Icon,
		Input,
		Modal,
		MOTION,
		PageHeader,
		Spinner
	} from '$lib/shared';

	let roles = $state<Role[]>([]);
	let loading = $state(true);
	let search = $state('');
	let viewMode = $state<'grid' | 'table'>('grid');

	let showCreateModal = $state(false);
	let newRoleName = $state('');
	let newRoleDesc = $state('');
	let creating = $state(false);

	let deleteTarget = $state<Role | null>(null);
	let deleting = $state(false);

	const viewTabs = new Tabs<'grid' | 'table'>({
		value: () => viewMode,
		onValueChange: (v) => (viewMode = v)
	});

	onMount(async () => {
		try {
			roles = await adminApi.getRoles();
		} catch (err: any) {
			toast.error(err.message || 'Failed to load roles');
		} finally {
			loading = false;
		}
	});

	let filteredRoles = $derived.by(() => {
		const q = search.trim().toLowerCase();
		if (!q) return roles;
		return roles.filter(
			(r) =>
				r.name.toLowerCase().includes(q) ||
				(r.description ?? '').toLowerCase().includes(q)
		);
	});

	const table = createTable<Role>(() => filteredRoles);

	let columns = $derived([
		table.display({
			id: 'role',
			header: 'Role',
			cell: ({ row }) => createSnippetRender(roleCell, row.isData() ? row.original : null)
		}),
		table.column({
			id: 'description',
			header: 'Description',
			accessor: (r) => r.description || '',
			cell: ({ value }) => createSnippetRender(descCell, String(value ?? ''))
		}),
		table.column({
			id: 'permissions',
			header: 'Permissions',
			accessor: (r) => r.permissions?.length ?? 0,
			cell: ({ value }) => createSnippetRender(permCell, Number(value ?? 0))
		}),
		table.display({
			id: 'actions',
			header: 'Actions',
			cell: ({ row }) => createSnippetRender(actionsCell, row.isData() ? row.original : null)
		})
	]);

	let vm = $derived(
		table.createViewModel(columns, {
			rowDataId: (r, i) => r.id ?? String(i),
			reuseKey: 'admin-roles'
		})
	);

	function openCreateModal() {
		newRoleName = '';
		newRoleDesc = '';
		showCreateModal = true;
	}

	async function handleCreateRole(e: SubmitEvent) {
		e.preventDefault();
		if (!newRoleName.trim()) {
			toast.error('Role name is required');
			return;
		}
		creating = true;
		try {
			const created = await adminApi.createRole({
				name: newRoleName.trim(),
				description: newRoleDesc.trim(),
				permissions: []
			});
			roles = [...roles, created];
			toast.success('Role created successfully');
			showCreateModal = false;
			newRoleName = '';
			newRoleDesc = '';
		} catch (err: any) {
			toast.error(err.message || 'Failed to create role');
		} finally {
			creating = false;
		}
	}

	async function handleConfirmDelete() {
		if (!deleteTarget?.id) return;
		deleting = true;
		try {
			await adminApi.deleteRole(deleteTarget.id);
			roles = roles.filter((r) => r.id !== deleteTarget!.id);
			toast.success(`Deleted role "${deleteTarget.name}"`);
			deleteTarget = null;
		} catch (err: any) {
			toast.error(err.message || 'Failed to delete role');
		} finally {
			deleting = false;
		}
	}
</script>

<svelte:head>
	<title>Roles | GoHeadless CMS</title>
</svelte:head>

{#snippet roleCell(role: Role | null)}
	{#if role}
		<div class="flex items-center gap-3">
			<div
				class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-[var(--brand-light)] text-[var(--brand)]"
			>
				<Icon name="shield" size={16} />
			</div>
			<a
				href="/admin/roles/{role.id}"
				class="font-medium text-[var(--text-primary)] transition-colors hover:text-[var(--brand)]"
			>
				{role.name}
			</a>
		</div>
	{/if}
{/snippet}

{#snippet descCell(desc: string)}
	<span class="block max-w-md truncate text-sm text-[var(--text-secondary)]">
		{desc || '—'}
	</span>
{/snippet}

{#snippet permCell(count: number)}
	<Badge variant={count > 0 ? 'brand' : 'default'}>
		{count} permission{count !== 1 ? 's' : ''}
	</Badge>
{/snippet}

{#snippet actionsCell(role: Role | null)}
	{#if role}
		<div class="flex items-center justify-end gap-1">
			<Button href="/admin/roles/{role.id}" variant="ghost" size="sm">
				<Icon name="edit" size={14} />
				Manage
			</Button>
			<button
				type="button"
				onclick={() => (deleteTarget = role)}
				class="flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg text-[var(--text-muted)] transition-colors hover:bg-[var(--danger-bg)] hover:text-[var(--danger)]"
				title="Delete role"
				aria-label="Delete {role.name}"
			>
				<Icon name="trash" size={14} />
			</button>
		</div>
	{/if}
{/snippet}

<div class="flex flex-col gap-6">
	<PageHeader
		title="Roles"
		description="Define access scopes and manage RBAC permissions across collections."
	>
		{#snippet actions()}
			<Button variant="primary" onclick={openCreateModal}>
				<Icon name="plus" size={16} />
				Create Role
			</Button>
		{/snippet}
	</PageHeader>

	<!-- Toolbar: Search & View Toggle -->
	{#if !loading && roles.length > 0}
		<div class="flex flex-wrap items-center justify-between gap-3">
			<div class="relative w-full max-w-xs">
				<Icon
					name="search"
					size={15}
					class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-[var(--text-muted)]"
				/>
				<Input
					bind:value={search}
					placeholder="Search roles…"
					inputClass="pl-9"
				/>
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
	{/if}

	{#if loading}
		<div class="card flex flex-col items-center justify-center gap-3 py-16">
			<Spinner size="lg" />
			<p class="text-sm text-[var(--text-muted)]">Loading roles…</p>
		</div>
	{:else if filteredRoles.length === 0}
		<EmptyState
			icon="shield"
			title={search ? 'No matching roles' : 'No roles yet'}
			description={search
				? `No roles match "${search}".`
				: 'Create your first role to start assigning permissions to users.'}
		>
			{#if search}
				<Button variant="outline" size="sm" onclick={() => (search = '')}>Clear search</Button>
			{:else}
				<Button variant="primary" size="sm" onclick={openCreateModal}>
					<Icon name="plus" size={14} />
					Create Role
				</Button>
			{/if}
		</EmptyState>
	{:else if viewMode === 'grid'}
		<div
			in:fade={{ duration: MOTION.fast }}
			class="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3"
		>
			{#each filteredRoles as role (role.id ?? role.name)}
				<div
					animate:flip={{ duration: MOTION.base, easing: MOTION.easeOut }}
					in:scale={{ start: 0.96, duration: MOTION.fast, easing: MOTION.easeOut }}
				>
					<Card interactive padding="md" class="flex h-full flex-col">
						<div class="flex items-start justify-between gap-3">
							<div
								class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-[var(--brand-light)] text-[var(--brand)]"
							>
								<Icon name="shield" size={18} />
							</div>
							<div class="flex items-center gap-1">
								<a
									href="/admin/roles/{role.id}"
									class="flex h-8 w-8 items-center justify-center rounded-lg text-[var(--text-muted)] transition-colors hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)]"
									title="Edit role"
									aria-label="Edit {role.name}"
								>
									<Icon name="edit" size={14} />
								</a>
								<button
									type="button"
									onclick={() => (deleteTarget = role)}
									class="flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg text-[var(--text-muted)] transition-colors hover:bg-[var(--danger-bg)] hover:text-[var(--danger)]"
									title="Delete role"
									aria-label="Delete {role.name}"
								>
									<Icon name="trash" size={14} />
								</button>
							</div>
						</div>

						<div class="mt-4 flex-1">
							<h3 class="text-base font-semibold text-[var(--text-primary)]">{role.name}</h3>
							<p class="mt-1 line-clamp-2 text-sm text-[var(--text-secondary)]">
								{role.description || 'No description provided.'}
							</p>
						</div>

						<div class="mt-5 flex items-center justify-between border-t border-[var(--border)] pt-4">
							<Badge variant={(role.permissions?.length ?? 0) > 0 ? 'brand' : 'default'}>
								{role.permissions?.length ?? 0} permission{(role.permissions?.length ?? 0) !== 1 ? 's' : ''}
							</Badge>
							<Button href="/admin/roles/{role.id}" variant="outline" size="sm">
								Manage
								<Icon name="arrow-right" size={13} />
							</Button>
						</div>
					</Card>
				</div>
			{/each}
		</div>
	{:else}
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
				{filteredRoles.length} of {roles.length} role{roles.length !== 1 ? 's' : ''}
			</div>
		</div>
	{/if}
</div>

<Modal bind:open={showCreateModal} title="Create Role" size="sm">
	<form id="create-role-form" onsubmit={handleCreateRole} class="flex flex-col gap-4">
		<Input
			id="newRoleName"
			label="Role Name"
			placeholder="e.g. Content Editor"
			required
			bind:value={newRoleName}
			disabled={creating}
		/>
		<div class="flex flex-col gap-1.5">
			<label for="newRoleDesc" class="text-xs font-medium text-[var(--text-primary)]">
				Description
			</label>
			<textarea
				id="newRoleDesc"
				rows="3"
				bind:value={newRoleDesc}
				disabled={creating}
				placeholder="Describe what users with this role can access…"
				class="w-full resize-none rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 py-2 text-sm text-[var(--text-primary)] placeholder:text-[var(--text-muted)] transition-colors hover:border-[var(--border-strong)] focus:border-[var(--brand)] focus:outline-none focus:ring-2 focus:ring-[var(--brand)]/20 disabled:opacity-60"
			></textarea>
		</div>
	</form>
	{#snippet footer()}
		<Button variant="ghost" size="sm" onclick={() => (showCreateModal = false)} disabled={creating}>
			Cancel
		</Button>
		<Button
			type="submit"
			variant="primary"
			size="sm"
			loading={creating}
			onclick={(e) => {
				e.preventDefault();
				const form = document.getElementById('create-role-form') as HTMLFormElement | null;
				form?.requestSubmit();
			}}
		>
			Create Role
		</Button>
	{/snippet}
</Modal>

<ConfirmDialog
	open={!!deleteTarget}
	title="Delete role"
	message="Are you sure you want to delete &quot;{deleteTarget?.name ?? ''}&quot;? Users assigned to this role may lose access."
	confirmLabel="Delete"
	loading={deleting}
	onconfirm={handleConfirmDelete}
	oncancel={() => (deleteTarget = null)}
/>
