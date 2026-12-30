<script lang="ts">
	import { onMount } from 'svelte';
	import { Avatar } from 'melt/builders';
	import { createTable, createSnippetRender, Render } from '@humanspeak/svelte-headless-table';
	import { adminApi, type Role } from '$lib/api/admin';
	import { uploadApi } from '$lib/api/upload';
	import { getFileUrl } from '$lib/utils/path';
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
		Spinner
	} from '$lib/shared';

	let users = $state<User[]>([]);
	let roles = $state<Role[]>([]);
	let loading = $state(true);
	let search = $state('');

	// Create modal state
	let showCreateModal = $state(false);
	let newUsername = $state('');
	let newEmail = $state('');
	let newPassword = $state('');
	let newRoleIds = $state<string[]>([]);
	let createRoleSearch = $state('');
	let creating = $state(false);

	// Edit modal state
	let showEditModal = $state(false);
	let editTarget = $state<User | null>(null);
	let editUsername = $state('');
	let editEmail = $state('');
	let editAvatarUrl = $state('');
	let editActive = $state(true);
	let editRoleIds = $state<string[]>([]);
	let editRoleSearch = $state('');
	let editPassword = $state('');
	let saving = $state(false);
	let uploadingAvatar = $state(false);
	let avatarInput: HTMLInputElement | undefined = $state();

	// Reset link state inside Edit modal
	let generatingReset = $state(false);
	let generatedResetUrl = $state('');
	let generatedResetExpiry = $state('');

	// Delete modal state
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

	function getUserRoleIds(u: User): string[] {
		const seen = new Set<string>();
		const out: string[] = [];
		for (const id of u.role_ids ?? []) {
			if (id && !seen.has(id)) {
				seen.add(id);
				out.push(id);
			}
		}
		if (u.role_id && !seen.has(u.role_id)) {
			seen.add(u.role_id);
			out.push(u.role_id);
		}
		return out;
	}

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

	function toggleRole(list: string[], id: string): string[] {
		return list.includes(id) ? list.filter((x) => x !== id) : [...list, id];
	}

	function filterRolesByQuery(query: string): Role[] {
		const q = query.trim().toLowerCase();
		if (!q) return roles;
		return roles.filter(
			(r) =>
				r.name.toLowerCase().includes(q) || (r.description ?? '').toLowerCase().includes(q)
		);
	}

	function allRoleIds(): string[] {
		return roles.map((r) => r.id).filter((id): id is string => Boolean(id));
	}

	let filteredUsers = $derived.by(() => {
		const q = search.trim().toLowerCase();
		if (!q) return users;
		return users.filter((u) => {
			if (u.username.toLowerCase().includes(q)) return true;
			if ((u.email ?? '').toLowerCase().includes(q)) return true;
			return getUserRoleIds(u).some((id) => getRoleName(id).toLowerCase().includes(q));
		});
	});

	const table = createTable<User>(() => filteredUsers);

	let columns = $derived([
		table.display({
			id: 'user',
			header: 'User',
			cell: ({ row }) => createSnippetRender(userCell, row.isData() ? row.original : null)
		}),
		table.display({
			id: 'role',
			header: 'Roles',
			cell: ({ row }) => createSnippetRender(roleCell, row.isData() ? row.original : null)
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
		newEmail = '';
		newPassword = '';
		newRoleIds = roles[0]?.id ? [roles[0].id] : [];
		createRoleSearch = '';
		showCreateModal = true;
	}

	function openEditModal(user: User) {
		editTarget = user;
		editUsername = user.username;
		editEmail = user.email ?? '';
		editAvatarUrl = user.avatar_url ?? '';
		editActive = user.active_status;
		editRoleIds = getUserRoleIds(user);
		editRoleSearch = '';
		editPassword = '';
		generatedResetUrl = '';
		generatedResetExpiry = '';
		showEditModal = true;
	}

	async function handleCreateUser(e: SubmitEvent) {
		e.preventDefault();
		if (!newUsername.trim() || !newPassword || newRoleIds.length === 0) {
			toast.error('Username, password, and at least one role are required');
			return;
		}
		creating = true;
		try {
			const created = await adminApi.createUser({
				username: newUsername.trim(),
				email: newEmail.trim() || undefined,
				password: newPassword,
				role_id: newRoleIds[0],
				role_ids: newRoleIds
			});
			users = [...users, created];
			toast.success('User created successfully');
			showCreateModal = false;
		} catch (err: any) {
			toast.error(err.message || 'Failed to create user');
		} finally {
			creating = false;
		}
	}

	async function handleAvatarUpload(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		uploadingAvatar = true;
		try {
			const res = await uploadApi.upload(file);
			editAvatarUrl = res.path;
			toast.success('Profile picture uploaded — save to apply');
		} catch (err: any) {
			toast.error(err.message || 'Failed to upload profile picture');
		} finally {
			uploadingAvatar = false;
			input.value = '';
		}
	}

	async function handleSaveUser(e: SubmitEvent) {
		e.preventDefault();
		if (!editTarget) return;
		if (!editUsername.trim()) {
			toast.error('Username is required');
			return;
		}
		if (editRoleIds.length === 0 && !editTarget.is_initial_admin) {
			toast.error('Select at least one role');
			return;
		}
		if (editPassword && editPassword.length < 6) {
			toast.error('New password must be at least 6 characters');
			return;
		}

		saving = true;
		try {
			const updated = await adminApi.updateUser(editTarget.id, {
				username: editUsername.trim(),
				email: editEmail.trim(),
				avatar_url: editAvatarUrl,
				active_status: editActive,
				role_id: editRoleIds[0] ?? '',
				role_ids: editRoleIds,
				password: editPassword ? editPassword : undefined
			});
			users = users.map((u) => (u.id === updated.id ? updated : u));
			toast.success(`Updated user "${updated.username}"`);
			showEditModal = false;
			editTarget = null;
		} catch (err: any) {
			toast.error(err.message || 'Failed to update user');
		} finally {
			saving = false;
		}
	}

	async function handleGenerateResetLink() {
		if (!editTarget) return;
		generatingReset = true;
		try {
			const res = await adminApi.createResetLink(editTarget.id);
			generatedResetUrl = `${window.location.origin}${res.reset_path}`;
			generatedResetExpiry = new Date(res.expires_at).toLocaleString();
			toast.success('Password reset link generated');
		} catch (err: any) {
			toast.error(err.message || 'Failed to generate reset link');
		} finally {
			generatingReset = false;
		}
	}

	async function copyResetLink() {
		if (!generatedResetUrl) return;
		try {
			await navigator.clipboard.writeText(generatedResetUrl);
			toast.success('Reset link copied to clipboard');
		} catch {
			toast.error('Failed to copy link');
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

{#snippet rolePicker(opts: {
	label: string;
	required?: boolean;
	selected: string[];
	query: string;
	disabled: boolean;
	onQuery: (v: string) => void;
	onToggle: (id: string) => void;
	onSelectAll: () => void;
	onClear: () => void;
})}
	{@const visible = filterRolesByQuery(opts.query)}
	<div class="flex flex-col gap-2">
		<div class="flex flex-wrap items-center justify-between gap-2">
			<span class="text-xs font-medium text-[var(--text-primary)]">
				{opts.label} ({opts.selected.length})
				{#if opts.required}<span class="text-[var(--danger)]">*</span>{/if}
			</span>
			{#if roles.length > 1}
				<div class="flex items-center gap-1">
					<button
						type="button"
						disabled={opts.disabled}
						onclick={opts.onSelectAll}
						class="cursor-pointer rounded px-1.5 py-0.5 text-[11px] font-medium text-[var(--text-muted)] transition-colors hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)] disabled:opacity-40"
					>
						Select all
					</button>
					{#if opts.selected.length > 0}
						<span class="text-[var(--border-strong)]">·</span>
						<button
							type="button"
							disabled={opts.disabled}
							onclick={opts.onClear}
							class="cursor-pointer rounded px-1.5 py-0.5 text-[11px] font-medium text-[var(--text-muted)] transition-colors hover:bg-[var(--surface-alt)] hover:text-[var(--danger)] disabled:opacity-40"
						>
							Clear
						</button>
					{/if}
				</div>
			{/if}
		</div>

		{#if opts.selected.length > 0}
			<div class="flex max-h-20 flex-wrap gap-1.5 overflow-y-auto">
				{#each opts.selected as id (id)}
					<span class="inline-flex items-center gap-1 rounded-full border border-[var(--brand)]/25 bg-[var(--brand-light)] py-0.5 pl-2.5 pr-1 text-xs font-medium text-[var(--brand)]">
						<span class="max-w-[140px] truncate">{getRoleName(id)}</span>
						<button
							type="button"
							disabled={opts.disabled}
							onclick={() => opts.onToggle(id)}
							aria-label="Remove {getRoleName(id)}"
							class="flex h-4 w-4 cursor-pointer items-center justify-center rounded-full transition-colors hover:bg-[var(--brand)]/20 disabled:opacity-40"
						>
							<Icon name="x" size={10} />
						</button>
					</span>
				{/each}
			</div>
		{/if}

		{#if roles.length === 0}
			<p class="rounded-xl border border-[var(--border)] bg-[var(--surface-alt)]/50 px-3 py-4 text-center text-xs text-[var(--text-muted)]">
				No roles available. Create a role first.
			</p>
		{:else}
			<div class="overflow-hidden rounded-xl border border-[var(--border)] bg-[var(--surface)]">
				{#if roles.length > 4}
					<div class="relative border-b border-[var(--border)] bg-[var(--surface-alt)]/50 p-2">
						<Icon
							name="search"
							size={14}
							class="pointer-events-none absolute top-1/2 left-4.5 -translate-y-1/2 text-[var(--text-muted)]"
						/>
						<input
							type="text"
							value={opts.query}
							oninput={(e) => opts.onQuery((e.currentTarget as HTMLInputElement).value)}
							placeholder="Filter {roles.length} roles by name or description…"
							disabled={opts.disabled}
							class="h-8 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] pl-8 {opts.query ? 'pr-7' : 'pr-3'} text-xs text-[var(--text-primary)] placeholder:text-[var(--text-muted)] focus:border-[var(--brand)] focus:outline-none"
						/>
						{#if opts.query}
							<button
								type="button"
								onclick={() => opts.onQuery('')}
								aria-label="Clear role filter"
								class="absolute top-1/2 right-4 -translate-y-1/2 cursor-pointer rounded p-0.5 text-[var(--text-muted)] hover:text-[var(--text-primary)]"
							>
								<Icon name="x" size={12} />
							</button>
						{/if}
					</div>
				{/if}

				<div class="max-h-48 divide-y divide-[var(--border)] overflow-y-auto">
					{#each visible as role (role.id)}
						{#if role.id}
							{@const checked = opts.selected.includes(role.id)}
							<label
								class="flex cursor-pointer items-center gap-3 px-3 py-2.5 text-sm transition-colors {checked
									? 'bg-[var(--brand-subtle)]'
									: 'hover:bg-[var(--surface-alt)]'}"
							>
								<input
									type="checkbox"
									{checked}
									onchange={() => opts.onToggle(role.id!)}
									disabled={opts.disabled}
									class="h-4 w-4 shrink-0"
								/>
								<div class="min-w-0 flex-1">
									<div class="truncate text-sm font-medium text-[var(--text-primary)]">
										{role.name}
									</div>
									{#if role.description}
										<div class="truncate text-[11px] text-[var(--text-muted)]">
											{role.description}
										</div>
									{/if}
								</div>
								<span class="shrink-0 rounded bg-[var(--surface-alt)] px-1.5 py-0.5 text-[10px] font-medium text-[var(--text-muted)]">
									{role.permissions?.length ?? 0} perm{(role.permissions?.length ?? 0) !== 1 ? 's' : ''}
								</span>
							</label>
						{/if}
					{:else}
						<div class="px-3 py-5 text-center text-xs text-[var(--text-muted)]">
							No roles match "{opts.query}".
						</div>
					{/each}
				</div>
			</div>
		{/if}
	</div>
{/snippet}

{#snippet userCell(user: User | null)}
	{#if user}
		<div class="flex items-center gap-3">
			{#if user.avatar_url}
				<img
					src={getFileUrl(user.avatar_url)}
					alt={user.username}
					class="h-8 w-8 shrink-0 rounded-lg border border-[var(--border)] object-cover"
				/>
			{:else}
				<span
					{...avatar.fallback}
					class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-[var(--brand-light)] text-xs font-semibold text-[var(--brand)]"
				>
					{getInitials(user.username)}
				</span>
			{/if}
			<div class="min-w-0">
				<div class="flex items-center gap-2">
					<span class="truncate font-medium text-[var(--text-primary)]">{user.username}</span>
					{#if user.is_initial_admin}
						<Badge variant="warning">Superadmin</Badge>
					{/if}
				</div>
				{#if user.email}
					<span class="block truncate text-xs text-[var(--text-muted)]">{user.email}</span>
				{/if}
			</div>
		</div>
	{/if}
{/snippet}

{#snippet roleCell(user: User | null)}
	{#if user}
		{@const rIds = getUserRoleIds(user)}
		<div class="flex flex-wrap gap-1">
			{#each rIds as id (id)}
				<Badge variant="default">{getRoleName(id)}</Badge>
			{:else}
				<span class="text-xs text-[var(--text-muted)]">—</span>
			{/each}
		</div>
	{/if}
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
		<div class="flex items-center justify-end gap-1">
			<button
				type="button"
				onclick={() => openEditModal(user)}
				class="flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg text-[var(--text-muted)] transition-colors hover:bg-[var(--brand-light)] hover:text-[var(--brand)]"
				title="Edit user"
				aria-label="Edit {user.username}"
			>
				<Icon name="edit" size={15} />
			</button>
			<button
				type="button"
				onclick={() => (deleteTarget = user)}
				disabled={user.is_initial_admin}
				class="flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg text-[var(--text-muted)] transition-colors hover:bg-[var(--danger-bg)] hover:text-[var(--danger)] disabled:cursor-not-allowed disabled:opacity-30 disabled:hover:bg-transparent disabled:hover:text-[var(--text-muted)]"
				title={user.is_initial_admin ? 'Cannot delete initial admin' : 'Delete user'}
				aria-label="Delete {user.username}"
			>
				<Icon name="trash" size={15} />
			</button>
		</div>
	{/if}
{/snippet}

<div class="flex flex-col gap-6">
	<PageHeader title="Users" description="Manage admin panel accounts, roles, and password resets.">
		{#snippet actions()}
			<Button variant="primary" size="sm" onclick={openCreateModal}>
				<Icon name="plus" size={16} />
				Add User
			</Button>
		{/snippet}
	</PageHeader>

	<!-- Search Toolbar -->
	{#if !loading && users.length > 0}
		<div class="flex items-center gap-3">
			<div class="relative w-full max-w-xs">
				<Icon
					name="search"
					size={15}
					class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-[var(--text-muted)]"
				/>
				<Input bind:value={search} placeholder="Search users or roles…" inputClass="pl-9" />
			</div>
		</div>
	{/if}

	{#if loading}
		<div class="card flex flex-col items-center justify-center gap-3 py-16">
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
				<table {...vm.current.tableAttrs} class="w-full border-collapse text-sm">
					<thead {...vm.current.tableHeadAttrs}>
						{#each vm.current.headerRows as headerRow (headerRow.id)}
							<tr class="border-b border-[var(--border)] bg-[var(--surface-alt)]">
								{#each headerRow.cells as cell (cell.id)}
									<th
										class="px-4 py-3 text-[11px] font-semibold tracking-wider whitespace-nowrap text-[var(--text-muted)] uppercase sm:px-5 {cell.id ===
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
										class="px-4 py-3.5 text-[var(--text-primary)] sm:px-5 {cell.id === 'actions'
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
				class="border-t border-[var(--border)] bg-[var(--surface-alt)] px-4 py-2.5 text-xs text-[var(--text-muted)] sm:px-5"
			>
				{filteredUsers.length} of {users.length} user{users.length !== 1 ? 's' : ''}
			</div>
		</div>
	{/if}
</div>

<!-- Create User Modal -->
<Modal bind:open={showCreateModal} title="Add User" size="md">
	<form id="create-user-form" onsubmit={handleCreateUser} class="flex flex-col gap-4">
		<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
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
				id="newEmail"
				label="Email (optional)"
				type="email"
				placeholder="jane@example.com"
				bind:value={newEmail}
				disabled={creating}
			/>
		</div>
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

		{@render rolePicker({
			label: 'Roles',
			required: true,
			selected: newRoleIds,
			query: createRoleSearch,
			disabled: creating,
			onQuery: (v) => (createRoleSearch = v),
			onToggle: (id) => (newRoleIds = toggleRole(newRoleIds, id)),
			onSelectAll: () => (newRoleIds = allRoleIds()),
			onClear: () => (newRoleIds = [])
		})}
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

<!-- Edit User Modal -->
<Modal bind:open={showEditModal} title="Edit User" size="md">
	<form id="edit-user-form" onsubmit={handleSaveUser} class="flex flex-col gap-5">
		<!-- Profile Picture -->
		<div class="flex flex-wrap items-center gap-4 rounded-xl border border-[var(--border)] bg-[var(--surface-alt)]/60 p-3.5">
			{#if editAvatarUrl}
				<img
					src={getFileUrl(editAvatarUrl)}
					alt={editUsername}
					class="h-14 w-14 shrink-0 rounded-xl border border-[var(--border)] object-cover"
				/>
			{:else}
				<span
					class="flex h-14 w-14 shrink-0 items-center justify-center rounded-xl bg-[var(--brand-light)] text-base font-semibold text-[var(--brand)]"
				>
					{getInitials(editUsername || 'U')}
				</span>
			{/if}
			<div class="flex min-w-0 flex-1 flex-col gap-1.5">
				<span class="text-xs font-medium text-[var(--text-primary)]">Profile Picture</span>
				<div class="flex flex-wrap items-center gap-2">
					<Button
						type="button"
						variant="outline"
						size="sm"
						loading={uploadingAvatar}
						onclick={() => avatarInput?.click()}
					>
						Upload Photo
					</Button>
					{#if editAvatarUrl}
						<Button
							type="button"
							variant="ghost"
							size="sm"
							onclick={() => (editAvatarUrl = '')}
						>
							Remove
						</Button>
					{/if}
				</div>
			</div>
			<input
				bind:this={avatarInput}
				type="file"
				accept="image/*"
				class="sr-only"
				onchange={handleAvatarUpload}
			/>
		</div>

		<!-- Identity -->
		<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
			<Input
				id="editUsername"
				label="Username"
				required
				bind:value={editUsername}
				disabled={saving}
			/>
			<Input
				id="editEmail"
				label="Email"
				type="email"
				placeholder="user@example.com"
				bind:value={editEmail}
				disabled={saving}
			/>
		</div>

		<!-- Status -->
		<label class="flex cursor-pointer items-center justify-between gap-4 rounded-xl border border-[var(--border)] px-3.5 py-2.5">
			<div>
				<div class="text-sm font-medium text-[var(--text-primary)]">Account Active</div>
				<div class="text-xs text-[var(--text-muted)]">
					{editTarget?.is_initial_admin
						? 'Initial superadmin cannot be disabled.'
						: 'Inactive users cannot sign in.'}
				</div>
			</div>
			<input
				type="checkbox"
				bind:checked={editActive}
				disabled={saving || Boolean(editTarget?.is_initial_admin)}
				class="h-4 w-4 shrink-0"
			/>
		</label>

		<!-- Multiple Roles -->
		{@render rolePicker({
			label: 'Assigned Roles',
			selected: editRoleIds,
			query: editRoleSearch,
			disabled: saving,
			onQuery: (v) => (editRoleSearch = v),
			onToggle: (id) => (editRoleIds = toggleRole(editRoleIds, id)),
			onSelectAll: () => (editRoleIds = allRoleIds()),
			onClear: () => (editRoleIds = [])
		})}

		<!-- Set Password -->
		<Input
			id="editPassword"
			label="New Password (optional)"
			type="password"
			placeholder="Leave blank to keep current password"
			autocomplete="new-password"
			bind:value={editPassword}
			disabled={saving}
		/>

		<!-- Generate Password Reset Link -->
		<div class="flex flex-col gap-2.5 rounded-xl border border-[var(--border)] bg-[var(--surface-alt)]/50 p-3.5">
			<div class="flex flex-wrap items-center justify-between gap-2">
				<div>
					<div class="text-xs font-semibold text-[var(--text-primary)]">Password Reset Link</div>
					<div class="text-[11px] text-[var(--text-muted)]">
						Generate a one-time link valid for 24 hours.
					</div>
				</div>
				<Button
					type="button"
					variant="outline"
					size="sm"
					loading={generatingReset}
					onclick={handleGenerateResetLink}
				>
					<Icon name="lock" size={13} />
					Create Reset Link
				</Button>
			</div>

			{#if generatedResetUrl}
				<div class="flex flex-col gap-1.5 pt-1">
					<div class="flex items-center gap-2">
						<input
							type="text"
							readonly
							value={generatedResetUrl}
							class="h-8 flex-1 font-mono text-xs"
							onclick={(e) => (e.currentTarget as HTMLInputElement).select()}
						/>
						<Button type="button" variant="primary" size="sm" onclick={copyResetLink}>
							Copy
						</Button>
					</div>
					<span class="text-[11px] text-[var(--text-muted)]">
						Expires {generatedResetExpiry}
					</span>
				</div>
			{/if}
		</div>
	</form>

	{#snippet footer()}
		<Button variant="ghost" size="sm" onclick={() => (showEditModal = false)} disabled={saving}>
			Cancel
		</Button>
		<Button
			type="submit"
			variant="primary"
			size="sm"
			loading={saving}
			onclick={(e) => {
				e.preventDefault();
				const form = document.getElementById('edit-user-form') as HTMLFormElement | null;
				form?.requestSubmit();
			}}
		>
			Save Changes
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
