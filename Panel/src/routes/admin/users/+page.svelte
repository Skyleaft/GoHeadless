<script lang="ts">
	import { onMount } from 'svelte';
	import { Avatar } from 'melt/builders';
	import { createTable, createSnippetRender, Render } from '@humanspeak/svelte-headless-table';
	import { adminApi, type Role } from '$lib/api/admin';
	import { toast } from '$lib/stores/toast';
	import type { User } from '$lib/stores/auth';
	import {
		Badge,
		Button,
		ConfirmDialog,
		EmptyState,
		Icon,
		Input,
		Modal,
		PageHeader,
		Select,
		Spinner
	} from '$lib/shared';

	let users = $state<User[]>([]);
	let roles = $state<Role[]>([]);
	let loading = $state(true);
	let search = $state('');

	let showCreateModal = $state(false);
	let newUsername = $state('');
	let newPassword = $state('');
	let newRoleId = $state('');
	let creating = $state(false);

	let deleteTarget = $state<User | null>(null);
	let deleting = $state(false);

	const avatar = new Avatar();

	onMount(async () => {
		try {
			const [u, r] = await Promise.all([adminApi.getUsers(), adminApi.getRoles()]);
			users = u;
			roles = r;
		} catch (err: any) {
			toast.error(err.message || 'Failed to load users');
		} finally {
			loading = false;
		}
	});

	function getRoleName(roleId: string): string {
		return roles.find((r) => r.id === roleId)?.name ?? 'Unknown';
	}

	function getInitials(name: string): string {
		return name
			.split(/[_\s-]/)
			.filter(Boolean)
			.map((n) => n[0].toUpperCase())
			.join('')
			.slice(0, 2);
	}

	let roleOptions = $derived(roles.map((r) => ({ value: r.id, label: r.name })));

	let filteredUsers = $derived.by(() => {
		const q = search.trim().toLowerCase();
		if (!q) return users;
		return users.filter(
			(u) =>
				u.username.toLowerCase().includes(q) || getRoleName(u.role_id).toLowerCase().includes(q)
		);
	});

	const table = createTable<User>(() => filteredUsers);

	let columns = $derived([
		table.display({
			id: 'user',
			header: 'User',
			cell: ({ row }) => createSnippetRender(userCell, row.isData() ? row.original : null)
		}),
		table.column({
			id: 'role',
			header: 'Role',
			accessor: (u) => getRoleName(u.role_id),
			cell: ({ value }) => createSnippetRender(roleCell, value)
		}),
		table.column({
			id: 'status',
			header: 'Status',
			accessor: (u) => u.active_status,
			cell: ({ value }) => createSnippetRender(statusCell, Boolean(value))
		}),
		table.display({
			id: 'actions',
			header: 'Actions',
			cell: ({ row }) => createSnippetRender(actionsCell, row.isData() ? row.original : null)
		})
	]);

	let vm = $derived(
		table.createViewModel(columns, {
			rowDataId: (u) => u.id,
			reuseKey: 'admin-users'
		})
	);

	function openCreateModal() {
		newUsername = '';
		newPassword = '';
		newRoleId = roles[0]?.id ?? '';
		showCreateModal = true;
	}

	async function handleCreateUser(e: SubmitEvent) {
		e.preventDefault();
		if (!newUsername.trim() || !newPassword || !newRoleId) {
			toast.error('All fields are required');
			return;
		}
		creating = true;
		try {
			const created = await adminApi.createUser({
				username: newUsername.trim(),
				password: newPassword,
				role_id: newRoleId
			});
			users = [...users, created];
			toast.success('User created successfully');
			showCreateModal = false;
			newUsername = '';
			newPassword = '';
		} catch (err: any) {
			toast.error(err.message || 'Failed to create user');
		} finally {
			creating = false;
		}
	}

	async function handleConfirmDelete() {
		if (!deleteTarget) return;
		deleting = true;
		try {
			await adminApi.deleteUser(deleteTarget.id);
			users = users.filter((u) => u.id !== deleteTarget!.id);
			toast.success(`Deleted user "${deleteTarget.username}"`);
			deleteTarget = null;
		} catch (err: any) {
			toast.error(err.message || 'Failed to delete user');
		} finally {
			deleting = false;
		}
	}
</script>

<svelte:head>
	<title>Users | GoHeadless CMS</title>
</svelte:head>

{#snippet userCell(user: User | null)}
	{#if user}
		<div class="gap-3 flex items-center">
			<span
				{...avatar.fallback}
				class="h-8 w-8 rounded-lg text-xs font-semibold flex shrink-0 items-center justify-center bg-[var(--brand-light)] text-[var(--brand)]"
			>
				{getInitials(user.username)}
			</span>
			<div class="min-w-0 gap-2 flex items-center">
				<span class="font-medium truncate text-[var(--text-primary)]">{user.username}</span>
				{#if user.is_initial_admin}
					<Badge variant="warning">Superadmin</Badge>
				{/if}
			</div>
		</div>
	{/if}
{/snippet}

{#snippet roleCell(roleName: string)}
	<Badge variant="default">{roleName}</Badge>
{/snippet}

{#snippet statusCell(active: boolean)}
	{#if active}
		<Badge variant="success">
			<span class="h-1.5 w-1.5 rounded-full bg-[var(--success)]"></span>
			Active
		</Badge>
	{:else}
		<Badge variant="default">
			<span class="h-1.5 w-1.5 rounded-full bg-[var(--text-muted)]"></span>
			Inactive
		</Badge>
	{/if}
{/snippet}

{#snippet actionsCell(user: User | null)}
	{#if user}
		<div class="flex items-center justify-end">
			<button
				type="button"
				onclick={() => (deleteTarget = user)}
				disabled={user.is_initial_admin}
				class="h-8 w-8 rounded-lg flex cursor-pointer items-center justify-center text-[var(--text-muted)] transition-colors hover:bg-[var(--danger-bg)] hover:text-[var(--danger)] disabled:cursor-not-allowed disabled:opacity-30 disabled:hover:bg-transparent disabled:hover:text-[var(--text-muted)]"
				title={user.is_initial_admin ? 'Cannot delete initial admin' : 'Delete user'}
				aria-label="Delete {user.username}"
			>
				<Icon name="trash" size={15} />
			</button>
		</div>
	{/if}
{/snippet}

<div class="gap-6 flex flex-col">
	<PageHeader title="Users" description="Manage admin panel accounts and role assignments.">
		{#snippet actions()}
			<Button variant="primary" onclick={openCreateModal}>
				<Icon name="plus" size={16} />
				Add User
			</Button>
		{/snippet}
	</PageHeader>

	<!-- Search Toolbar -->
	{#if !loading && users.length > 0}
		<div class="gap-3 flex items-center">
			<div class="max-w-xs relative w-full">
				<Icon
					name="search"
					size={15}
					class="left-3 pointer-events-none absolute top-1/2 -translate-y-1/2 text-[var(--text-muted)]"
				/>
				<Input bind:value={search} placeholder="Search users or roles…" inputClass="pl-9" />
			</div>
		</div>
	{/if}

	{#if loading}
		<div class="card gap-3 py-16 flex flex-col items-center justify-center">
			<Spinner size="lg" />
			<p class="text-sm text-[var(--text-muted)]">Loading users…</p>
		</div>
	{:else if filteredUsers.length === 0}
		<EmptyState
			icon="users"
			title={search ? 'No matching users' : 'No users yet'}
			description={search
				? `No users match "${search}".`
				: 'Create your first user account to grant access to the admin panel.'}
		>
			{#if search}
				<Button variant="outline" size="sm" onclick={() => (search = '')}>Clear search</Button>
			{:else}
				<Button variant="primary" size="sm" onclick={openCreateModal}>
					<Icon name="plus" size={14} />
					Add User
				</Button>
			{/if}
		</EmptyState>
	{:else}
		<div class="card overflow-hidden">
			<div class="overflow-x-auto">
				<table {...vm.current.tableAttrs} class="text-sm w-full border-collapse">
					<thead {...vm.current.tableHeadAttrs}>
						{#each vm.current.headerRows as headerRow (headerRow.id)}
							<tr class="border-b border-[var(--border)] bg-[var(--surface-alt)]">
								{#each headerRow.cells as cell (cell.id)}
									<th
										class="px-5 py-3 font-semibold tracking-wider text-[11px] whitespace-nowrap text-[var(--text-muted)] uppercase {cell.id ===
										'actions'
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

			<div
				class="px-5 py-2.5 text-xs border-t border-[var(--border)] bg-[var(--surface-alt)] text-[var(--text-muted)]"
			>
				{filteredUsers.length} of {users.length} user{users.length !== 1 ? 's' : ''}
			</div>
		</div>
	{/if}
</div>

<Modal bind:open={showCreateModal} title="Add User" size="sm">
	<form id="create-user-form" onsubmit={handleCreateUser} class="gap-4 flex flex-col">
		<Input
			id="newUsername"
			label="Username"
			placeholder="e.g. jane_doe"
			autocomplete="off"
			required
			bind:value={newUsername}
			disabled={creating}
		/>
		<Input
			id="newPassword"
			label="Password"
			type="password"
			placeholder="••••••••"
			autocomplete="new-password"
			required
			bind:value={newPassword}
			disabled={creating}
		/>
		<Select
			id="newRoleId"
			label="Role"
			placeholder="Select a role…"
			options={roleOptions}
			required
			disabled={creating}
			bind:value={newRoleId}
		/>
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
				const form = document.getElementById('create-user-form') as HTMLFormElement | null;
				form?.requestSubmit();
			}}
		>
			Create User
		</Button>
	{/snippet}
</Modal>

<ConfirmDialog
	open={!!deleteTarget}
	title="Delete user"
	message="Are you sure you want to delete &quot;{deleteTarget?.username ??
		''}&quot;? This action cannot be undone."
	confirmLabel="Delete"
	loading={deleting}
	onconfirm={handleConfirmDelete}
	oncancel={() => (deleteTarget = null)}
/>
