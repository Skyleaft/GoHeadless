<script lang="ts">
	import { onMount } from 'svelte';
	import { flip } from 'svelte/animate';
	import { fade, fly } from 'svelte/transition';
	import { Tabs, Toggle } from 'melt/builders';
	import type { Collection, Field, FieldType } from '$lib/types/collection';
	import FieldEditor from './FieldEditor.svelte';
	import { Badge, Button, Card, EmptyState, Icon, Input, MOTION, type IconName } from '$lib/shared';
	import { adminApi, type Role } from '$lib/api/admin';

	interface Props {
		initial?: Partial<Collection>;
		loading?: boolean;
		isEditMode?: boolean;
		onsubmit?: (collection: Omit<Collection, 'id'>) => void;
	}

	let { initial, loading = false, isEditMode = false, onsubmit }: Props = $props();

	let name = $state(initial?.name ?? '');
	let slug = $state(initial?.slug ?? '');
	let group = $state(initial?.group ?? '');
	let description = $state(initial?.description ?? '');
	let fields = $state<(Field & { _uid: number })[]>(
		(initial?.fields ?? []).map((f, i) => ({ ...f, _uid: i + 1 }))
	);
	let nextUid = (initial?.fields?.length ?? 0) + 1;

	let access = $state(
		initial?.access ?? {
			is_public: false,
			allowed_roles: [],
			crud_policy: { create: [], read: [], update: [], delete: [] }
		}
	);
	let slugEdited = $state(Boolean(initial?.slug));
	let roles = $state<Role[]>([]);
	const tabOrder = ['details', 'fields', 'access'] as const;
	type FormTab = (typeof tabOrder)[number];

	let activeTab = $state<FormTab>('details');
	let tabDirection = $state<1 | -1>(1);

	function goToTab(next: FormTab) {
		if (next === activeTab) return;
		tabDirection = tabOrder.indexOf(next) > tabOrder.indexOf(activeTab) ? 1 : -1;
		activeTab = next;
	}

	const formTabs = new Tabs<FormTab>({
		value: () => activeTab,
		onValueChange: (v) => goToTab(v)
	});

	const publicToggle = new Toggle({
		value: () => Boolean(access.is_public),
		onValueChange: (v) => {
			access = { ...access, is_public: v };
		}
	});

	// Search state for each action
	let searchTerms = $state({ create: '', read: '', update: '', delete: '' });
	let openDropdown = $state<string | null>(null);

	onMount(async () => {
		try {
			roles = await adminApi.getRoles();
		} catch {
			// roles optional if non-admin or unavailable
		}
	});

	// Auto-generate slug from name
	$effect(() => {
		if (!slugEdited && name && !isEditMode) {
			slug = name
				.toLowerCase()
				.trim()
				.replace(/\s+/g, '-')
				.replace(/[^a-z0-9-]/g, '');
		}
	});

	const quickFieldTemplates: { label: string; type: FieldType; key: string; icon: IconName }[] = [
		{ label: 'Text', type: 'text', key: 'title', icon: 'file' },
		{ label: 'Textarea', type: 'textarea', key: 'content', icon: 'book' },
		{ label: 'Rich Text', type: 'richtext', key: 'body', icon: 'edit' },
		{ label: 'Number', type: 'number', key: 'count', icon: 'code' },
		{ label: 'Toggle', type: 'toggle', key: 'published', icon: 'check' },
		{ label: 'Date', type: 'datepicker', key: 'published_at', icon: 'dashboard' },
		{ label: 'Image', type: 'image', key: 'cover_image', icon: 'layers' }
	];

	function createEmptyField(preset?: {
		label: string;
		type: FieldType;
		key: string;
	}): Field & { _uid: number } {
		const uid = nextUid++;
		return {
			_uid: uid,
			key: preset ? preset.key : '',
			label: preset ? preset.label : '',
			type: preset ? preset.type : 'text',
			required: false,
			unique: false,
			is_array: false,
			array_config: { unique_items: false },
			searchable: true,
			internal: false
		};
	}

	function addField(preset?: { label: string; type: FieldType; key: string }) {
		fields = [...fields, createEmptyField(preset)];
		if (errors.fields) errors = { ...errors, fields: undefined };
	}

	function removeField(i: number) {
		fields = fields.filter((_, idx) => idx !== i);
	}

	let errors = $state<{ name?: string; slug?: string; fields?: string }>({});

	function validate() {
		const e: typeof errors = {};
		if (!name.trim()) e.name = 'Collection name is required';
		if (!slug.trim()) e.slug = 'API slug is required';
		else if (!/^[a-z0-9-]+$/.test(slug)) {
			e.slug = 'Use lowercase letters, numbers, and hyphens only';
		}
		if (fields.length === 0) e.fields = 'Add at least one field to your collection';
		else if (fields.some((f) => !f.key.trim())) {
			e.fields = 'Every field must have a key';
		}
		errors = e;

		if (e.name || e.slug) goToTab('details');
		else if (e.fields) goToTab('fields');

		return Object.keys(e).length === 0;
	}

	function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!validate()) return;
		const cleanedFields: Field[] = fields.map(({ _uid, ...rest }) => rest);
		onsubmit?.({
			name: name.trim(),
			slug: slug.trim(),
			group: group.trim() || undefined,
			description: description.trim(),
			fields: cleanedFields,
			access
		});
	}

	const actionConfigs = [
		{ key: 'create', label: 'Create', color: '#059669', desc: 'POST new records' },
		{ key: 'read', label: 'Read', color: '#2563eb', desc: 'GET records' },
		{ key: 'update', label: 'Update', color: '#d97706', desc: 'PUT existing records' },
		{ key: 'delete', label: 'Delete', color: '#dc2626', desc: 'DELETE records' }
	] as const;

	function getPolicyForAction(action: string): string[] {
		return access.crud_policy?.[action as keyof typeof access.crud_policy] ?? [];
	}

	function toggleRole(action: string, roleId: string) {
		if (!access.crud_policy) {
			access.crud_policy = { create: [], read: [], update: [], delete: [] };
		}
		const key = action as keyof typeof access.crud_policy;
		const policy = access.crud_policy[key];
		access.crud_policy = {
			...access.crud_policy,
			[key]: policy.includes(roleId) ? policy.filter((id) => id !== roleId) : [...policy, roleId]
		};
	}

	function selectAllRoles(action: string) {
		if (!access.crud_policy) {
			access.crud_policy = { create: [], read: [], update: [], delete: [] };
		}
		const key = action as keyof typeof access.crud_policy;
		access.crud_policy = { ...access.crud_policy, [key]: roles.map((r) => r.id ?? '') };
	}

	function clearAllRoles(action: string) {
		if (!access.crud_policy) {
			access.crud_policy = { create: [], read: [], update: [], delete: [] };
		}
		const key = action as keyof typeof access.crud_policy;
		access.crud_policy = { ...access.crud_policy, [key]: [] };
	}

	function getFilteredRoles(action: string): Role[] {
		const term = (searchTerms[action as keyof typeof searchTerms] ?? '').trim().toLowerCase();
		if (!term) return roles;
		return roles.filter((r) => r.name.toLowerCase().includes(term));
	}

	function getRoleNameById(roleId: string): string {
		return roles.find((r) => r.id === roleId)?.name ?? roleId;
	}

	function dropdown(node: HTMLElement, key: string) {
		const handleClick = (e: MouseEvent) => {
			if (!node.contains(e.target as Node) && openDropdown === key) {
				openDropdown = null;
			}
		};
		const handleKey = (e: KeyboardEvent) => {
			if (e.key === 'Escape' && openDropdown === key) {
				openDropdown = null;
			}
		};
		document.addEventListener('click', handleClick);
		document.addEventListener('keydown', handleKey);
		return {
			destroy() {
				document.removeEventListener('click', handleClick);
				document.removeEventListener('keydown', handleKey);
			}
		};
	}

	let hasDetailsError = $derived(Boolean(errors.name || errors.slug));
	let hasFieldsError = $derived(Boolean(errors.fields));
</script>

<form onsubmit={handleSubmit} class="gap-6 flex flex-col">
	<!-- Step Tabs (Melt UI Tabs) -->
	<div
		{...formTabs.triggerList}
		class="inline-flex w-full gap-1 overflow-x-auto rounded-xl border border-[var(--border)] bg-[var(--surface-alt)] p-1 sm:w-fit"
	>
		<button
			{...formTabs.getTrigger('details')}
			type="button"
			class="gap-2 rounded-lg px-3.5 py-2 text-sm font-medium data-[active]:shadow-xs inline-flex cursor-pointer items-center text-[var(--text-muted)] transition-colors hover:text-[var(--text-primary)] data-[active]:bg-[var(--surface)] data-[active]:text-[var(--text-primary)]"
		>
			<span
				class="h-5 w-5 font-semibold flex items-center justify-center rounded-full bg-[var(--surface-alt)] text-[11px]"
				>1</span
			>
			<span>Details</span>
			{#if hasDetailsError}
				<span class="h-2 w-2 rounded-full bg-[var(--danger)]" aria-label="Has errors"></span>
			{/if}
		</button>

		<button
			{...formTabs.getTrigger('fields')}
			type="button"
			class="gap-2 rounded-lg px-3.5 py-2 text-sm font-medium data-[active]:shadow-xs inline-flex cursor-pointer items-center text-[var(--text-muted)] transition-colors hover:text-[var(--text-primary)] data-[active]:bg-[var(--surface)] data-[active]:text-[var(--text-primary)]"
		>
			<span
				class="h-5 w-5 font-semibold flex items-center justify-center rounded-full bg-[var(--surface-alt)] text-[11px]"
				>2</span
			>
			<span>Fields</span>
			<Badge variant={fields.length > 0 ? 'brand' : 'default'}>{fields.length}</Badge>
			{#if hasFieldsError}
				<span class="h-2 w-2 rounded-full bg-[var(--danger)]" aria-label="Has errors"></span>
			{/if}
		</button>

		<button
			{...formTabs.getTrigger('access')}
			type="button"
			class="gap-2 rounded-lg px-3.5 py-2 text-sm font-medium data-[active]:shadow-xs inline-flex cursor-pointer items-center text-[var(--text-muted)] transition-colors hover:text-[var(--text-primary)] data-[active]:bg-[var(--surface)] data-[active]:text-[var(--text-primary)]"
		>
			<span
				class="h-5 w-5 font-semibold flex items-center justify-center rounded-full bg-[var(--surface-alt)] text-[11px]"
				>3</span
			>
			<span>Access</span>
			{#if access.is_public}
				<Badge variant="success">Public</Badge>
			{/if}
		</button>
	</div>

	<!-- Tab 1: Details -->
	<div
		{...formTabs.getContent('details')}
		class="tab-panel {tabDirection === 1 ? 'from-right' : 'from-left'}"
	>
		<Card padding="lg">
			{#snippet header()}
				<h2 class="text-sm font-semibold text-[var(--text-primary)]">Collection Details</h2>
				<p class="mt-0.5 text-xs text-[var(--text-muted)]">
					Basic metadata and the generated REST API endpoint slug.
				</p>
			{/snippet}

			<div class="gap-5 sm:grid-cols-2 grid grid-cols-1">
				<Input
					id="collection-name"
					label="Collection Name"
					placeholder="e.g. Blog Articles"
					bind:value={name}
					error={errors.name}
					required
					disabled={isEditMode}
				/>

				<div class="gap-1.5 flex flex-col">
					<label for="collection-slug" class="text-xs font-medium text-[var(--text-primary)]">
						API Slug <span class="ml-0.5 text-[var(--danger)]">*</span>
					</label>
					<div class="relative">
						<span
							class="left-3 font-mono text-xs pointer-events-none absolute top-1/2 -translate-y-1/2 text-[var(--text-muted)]"
						>
							/
						</span>
						<input
							id="collection-slug"
							bind:value={slug}
							oninput={() => (slugEdited = true)}
							placeholder="blog-articles"
							disabled={isEditMode}
							class="h-9 rounded-lg pr-3 pl-6 font-mono text-sm w-full border bg-[var(--surface)] text-[var(--text-primary)] transition-colors placeholder:text-[var(--text-muted)] focus:ring-2 focus:outline-none disabled:cursor-not-allowed disabled:opacity-60 {errors.slug
								? 'border-[var(--danger)] focus:border-[var(--danger)] focus:ring-[var(--danger)]/20'
								: 'border-[var(--border)] hover:border-[var(--border-strong)] focus:border-[var(--brand)] focus:ring-[var(--brand)]/20'}"
						/>
					</div>
					{#if errors.slug}
						<p class="text-xs text-[var(--danger)]">{errors.slug}</p>
					{:else if slug}
						<p class="gap-1.5 text-xs flex items-center text-[var(--text-muted)]">
							<span>Endpoint:</span>
							<code
								class="rounded px-1.5 py-0.5 font-mono bg-[var(--surface-alt)] text-[11px] text-[var(--text-secondary)]"
							>
								/api/v1/content/{slug}
							</code>
						</p>
					{/if}
				</div>

				<div class="gap-1.5 sm:col-span-2 flex flex-col">
					<label for="collection-group" class="text-xs font-medium text-[var(--text-primary)]">
						Group <span class="font-normal text-[var(--text-muted)]">(optional)</span>
					</label>
					<input
						id="collection-group"
						list="collection-group-suggestions"
						bind:value={group}
						placeholder="e.g. Blog, E-Commerce, Marketing"
						class="h-9 rounded-lg px-3 text-sm w-full border border-[var(--border)] bg-[var(--surface)] text-[var(--text-primary)] transition-colors placeholder:text-[var(--text-muted)] hover:border-[var(--border-strong)] focus:border-[var(--brand)] focus:ring-2 focus:ring-[var(--brand)]/20 focus:outline-none"
					/>
					<datalist id="collection-group-suggestions">
						<option value="Blog"></option>
						<option value="E-Commerce"></option>
						<option value="Marketing"></option>
						<option value="Core"></option>
					</datalist>
				</div>

				<div class="gap-1.5 sm:col-span-2 flex flex-col">
					<label
						for="collection-description"
						class="text-xs font-medium text-[var(--text-primary)]"
					>
						Description
					</label>
					<textarea
						id="collection-description"
						rows="3"
						bind:value={description}
						placeholder="Briefly describe what kind of records this collection stores…"
						class="rounded-lg px-3 py-2 text-sm w-full resize-none border border-[var(--border)] bg-[var(--surface)] text-[var(--text-primary)] transition-colors placeholder:text-[var(--text-muted)] hover:border-[var(--border-strong)] focus:border-[var(--brand)] focus:ring-2 focus:ring-[var(--brand)]/20 focus:outline-none"
					></textarea>
				</div>
			</div>

			{#snippet footer()}
				<div class="flex justify-end">
					<Button type="button" variant="outline" size="sm" onclick={() => goToTab('fields')}>
						Next: Fields
						<Icon name="arrow-right" size={14} />
					</Button>
				</div>
			{/snippet}
		</Card>
	</div>

	<!-- Tab 2: Fields -->
	<div
		{...formTabs.getContent('fields')}
		class="tab-panel {tabDirection === 1 ? 'from-right' : 'from-left'}"
	>
		<Card padding="lg">
			{#snippet header()}
				<div class="gap-3 flex flex-wrap items-center justify-between">
					<div>
						<h2 class="text-sm font-semibold text-[var(--text-primary)]">Schema Fields</h2>
						<p class="mt-0.5 text-xs text-[var(--text-muted)]">
							Define field types, keys, and validation rules.
						</p>
					</div>
					<Button variant="primary" size="sm" type="button" onclick={() => addField()}>
						<Icon name="plus" size={14} />
						Add Field
					</Button>
				</div>
			{/snippet}

			<div class="gap-4 flex flex-col">
				{#if errors.fields}
					<div
						class="gap-2 rounded-lg px-3.5 py-2.5 text-xs font-medium flex items-center border border-[var(--danger)]/30 bg-[var(--danger-bg)] text-[var(--danger)]"
					>
						<Icon name="alert" size={14} />
						<span>{errors.fields}</span>
					</div>
				{/if}

				<!-- Quick-add starter fields -->
				<div
					class="gap-1.5 rounded-lg px-3 py-2 flex flex-wrap items-center border border-[var(--border)] bg-[var(--surface-alt)]"
				>
					<span class="mr-1 font-medium text-[11px] text-[var(--text-muted)]">Quick add:</span>
					{#each quickFieldTemplates as tpl}
						<button
							type="button"
							onclick={() => addField(tpl)}
							class="gap-1 rounded-md px-2 py-1 text-xs font-medium inline-flex cursor-pointer items-center border border-[var(--border)] bg-[var(--surface)] text-[var(--text-secondary)] transition-colors hover:border-[var(--brand)]/40 hover:text-[var(--brand)]"
						>
							<Icon name={tpl.icon} size={12} />
							{tpl.label}
						</button>
					{/each}
				</div>

				{#if fields.length === 0}
					<EmptyState
						icon="layers"
						title="No fields yet"
						description="Use a quick-add template above or click Add Field to build your schema."
					>
						<Button type="button" variant="primary" size="sm" onclick={() => addField()}>
							<Icon name="plus" size={14} />
							Add First Field
						</Button>
					</EmptyState>
				{:else}
					<div class="gap-3 flex flex-col">
						{#each fields as field, i (field._uid)}
							<div
								animate:flip={{ duration: MOTION.base, easing: MOTION.easeOut }}
								in:fly={{ y: 8, duration: MOTION.fast, easing: MOTION.easeOut }}
							>
								<FieldEditor bind:field={fields[i]} onremove={() => removeField(i)} />
							</div>
						{/each}

						<button
							type="button"
							onclick={() => addField()}
							class="gap-2 rounded-xl px-4 py-3 text-sm font-medium flex w-full cursor-pointer items-center justify-center border border-dashed border-[var(--border-strong)] bg-[var(--surface-alt)]/50 text-[var(--text-secondary)] transition-colors hover:border-[var(--brand)] hover:bg-[var(--brand-subtle)] hover:text-[var(--brand)]"
						>
							<Icon name="plus" size={16} />
							<span>Add Field</span>
						</button>
					</div>
				{/if}
			</div>

			{#snippet footer()}
				<div class="flex items-center justify-between">
					<Button type="button" variant="ghost" size="sm" onclick={() => goToTab('details')}>
						<Icon name="chevron-left" size={14} />
						Details
					</Button>
					<Button type="button" variant="outline" size="sm" onclick={() => goToTab('access')}>
						Next: Access
						<Icon name="arrow-right" size={14} />
					</Button>
				</div>
			{/snippet}
		</Card>
	</div>

	<!-- Tab 3: Access Control -->
	<div
		{...formTabs.getContent('access')}
		class="tab-panel {tabDirection === 1 ? 'from-right' : 'from-left'}"
	>
		<Card padding="lg">
			{#snippet header()}
				<h2 class="text-sm font-semibold text-[var(--text-primary)]">Access Control</h2>
				<p class="mt-0.5 text-xs text-[var(--text-muted)]">
					Control public read access and per-role CRUD policies.
				</p>
			{/snippet}

			<div class="gap-6 flex flex-col">
				<!-- Public Read Toggle (Melt UI Toggle) -->
				<div
					class="gap-4 rounded-xl px-4 py-3.5 flex items-center justify-between border border-[var(--border)] bg-[var(--surface-alt)]"
				>
					<div>
						<p class="text-sm font-medium text-[var(--text-primary)]">Public Read Access (GET)</p>
						<p class="text-xs text-[var(--text-muted)]">
							Allow unauthenticated requests to read records from this collection.
						</p>
					</div>
					<button
						{...publicToggle.trigger}
						type="button"
						aria-label="Toggle public read access"
						class="h-6 w-11 relative inline-flex shrink-0 cursor-pointer items-center rounded-full border border-transparent transition-colors {publicToggle.value
							? 'bg-[var(--brand)]'
							: 'bg-[var(--border-strong)]'}"
					>
						<span
							class="h-5 w-5 bg-white shadow-sm inline-block rounded-full transition-transform {publicToggle.value
								? 'translate-x-5'
								: 'translate-x-0.5'}"
						></span>
					</button>
				</div>

				<!-- CRUD Role Assignment -->
				<div class="gap-4 md:grid-cols-2 grid grid-cols-1">
					{#each actionConfigs as actionDef (actionDef.key)}
						{@const selectedRoles = getPolicyForAction(actionDef.key)}
						{@const filteredRoles = getFilteredRoles(actionDef.key)}
						{@const isOpen = openDropdown === actionDef.key}
						<div
							use:dropdown={actionDef.key}
							class="gap-3 rounded-xl p-4 relative flex flex-col border border-[var(--border)] bg-[var(--surface)]"
							class:z-40={isOpen}
						>
							<div class="flex items-center justify-between">
								<div>
									<span
										class="text-xs font-semibold tracking-wide uppercase"
										style="color: {actionDef.color}"
									>
										{actionDef.label}
									</span>
									<p class="text-[11px] text-[var(--text-muted)]">{actionDef.desc}</p>
								</div>
								<div class="gap-2 flex items-center">
									<Badge variant="default">{selectedRoles.length}</Badge>
									{#if selectedRoles.length > 0}
										<button
											type="button"
											onclick={() => clearAllRoles(actionDef.key)}
											class="font-medium cursor-pointer text-[11px] text-[var(--text-muted)] transition-colors hover:text-[var(--danger)]"
										>
											Clear
										</button>
									{/if}
								</div>
							</div>

							<!-- Selected role chips -->
							<div class="gap-1.5 flex min-h-[28px] flex-wrap">
								{#each selectedRoles as roleId}
									<span
										class="gap-1 rounded-md px-2 py-0.5 text-xs font-medium inline-flex items-center border border-[var(--border)] bg-[var(--surface-alt)] text-[var(--text-primary)]"
									>
										{getRoleNameById(roleId)}
										<button
											type="button"
											aria-label="Remove {getRoleNameById(roleId)} from {actionDef.label}"
											onclick={() => toggleRole(actionDef.key, roleId)}
											class="cursor-pointer text-[var(--text-muted)] hover:text-[var(--danger)]"
										>
											<Icon name="x" size={12} />
										</button>
									</span>
								{:else}
									<span class="text-xs text-[var(--text-muted)]">No roles assigned</span>
								{/each}
							</div>

							<!-- Role search picker -->
							<div class="relative">
								<Icon
									name="search"
									size={14}
									class="left-2.5 pointer-events-none absolute top-1/2 -translate-y-1/2 text-[var(--text-muted)]"
								/>
								<input
									type="text"
									placeholder="Search roles…"
									value={searchTerms[actionDef.key] ?? ''}
									oninput={(e) => {
										searchTerms = {
											...searchTerms,
											[actionDef.key]: (e.target as HTMLInputElement).value
										};
										openDropdown = actionDef.key;
									}}
									onfocus={() => (openDropdown = actionDef.key)}
									class="h-8 rounded-lg pr-3 pl-8 text-xs w-full border border-[var(--border)] bg-[var(--surface-alt)] text-[var(--text-primary)] placeholder:text-[var(--text-muted)] focus:border-[var(--brand)] focus:outline-none"
									autocomplete="off"
								/>

								{#if isOpen && roles.length > 0}
									<div
										in:fly={{ y: -4, duration: MOTION.fast, easing: MOTION.easeOut }}
										class="mt-1.5 max-h-44 rounded-lg p-1 shadow-lg w-full overflow-auto border border-[var(--border)] bg-[var(--surface)]"
									>
										{#if filteredRoles.length > 1}
											<button
												type="button"
												onclick={() => selectAllRoles(actionDef.key)}
												class="rounded-md px-2.5 py-1.5 text-xs font-medium w-full cursor-pointer text-left text-[var(--brand)] hover:bg-[var(--brand-light)]"
											>
												Select all ({filteredRoles.length})
											</button>
										{/if}
										{#each filteredRoles as role (role.id)}
											{@const isSelected = selectedRoles.includes(role.id ?? '')}
											<button
												type="button"
												onclick={() => toggleRole(actionDef.key, role.id ?? '')}
												class="rounded-md px-2.5 py-1.5 text-xs flex w-full cursor-pointer items-center justify-between text-left transition-colors {isSelected
													? 'font-medium bg-[var(--brand-light)] text-[var(--brand)]'
													: 'text-[var(--text-primary)] hover:bg-[var(--surface-alt)]'}"
											>
												<span class="truncate">{role.name}</span>
												{#if isSelected}
													<Icon name="check" size={13} strokeWidth={2.5} />
												{/if}
											</button>
										{:else}
											<p class="px-2.5 py-2 text-center text-xs text-[var(--text-muted)]">
												No roles found
											</p>
										{/each}
									</div>
								{/if}
							</div>
						</div>
					{/each}
				</div>
			</div>

			{#snippet footer()}
				<div class="flex justify-start">
					<Button type="button" variant="ghost" size="sm" onclick={() => goToTab('fields')}>
						<Icon name="chevron-left" size={14} />
						Fields
					</Button>
				</div>
			{/snippet}
		</Card>
	</div>

	<!-- Persistent Submit Bar -->
	<div class="gap-3 pt-5 pb-6 flex items-center justify-end border-t border-[var(--border)]">
		<Button href="/collections" variant="ghost">Cancel</Button>
		<Button type="submit" variant="primary" {loading}>
			{#if loading}
				Saving…
			{:else}
				<Icon name="check" size={15} />
				{isEditMode ? 'Save Changes' : 'Create Collection'}
			{/if}
		</Button>
	</div>
</form>

<style>
	.tab-panel[data-active].from-right {
		animation: tab-slide-from-right 220ms cubic-bezier(0.16, 1, 0.3, 1) both;
	}

	.tab-panel[data-active].from-left {
		animation: tab-slide-from-left 220ms cubic-bezier(0.16, 1, 0.3, 1) both;
	}

	@keyframes tab-slide-from-right {
		from {
			opacity: 0;
			transform: translateX(20px);
		}
		to {
			opacity: 1;
			transform: translateX(0);
		}
	}

	@keyframes tab-slide-from-left {
		from {
			opacity: 0;
			transform: translateX(-20px);
		}
		to {
			opacity: 1;
			transform: translateX(0);
		}
	}
</style>
