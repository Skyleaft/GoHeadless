<script lang="ts">
	import { flip } from 'svelte/animate';
	import { fade, fly, scale, slide } from 'svelte/transition';
	import { Tabs, Toggle } from 'melt/builders';
	import {
		Badge,
		Button,
		Card,
		DataTable,
		EmptyState,
		Icon,
		Input,
		Modal,
		MOTION,
		PageHeader,
		Select,
		Spinner,
		type DataTableColumn,
		type IconName
	} from '$lib/shared';
	import { toast } from '$lib/stores/toast';
	import { theme, toggleTheme } from '$lib/stores/theme';

	let sampleText = $state('Hello GoHeadless');
	let selectedRole = $state('editor');
	let modalOpen = $state(false);
	let showTransitions = $state(true);
	let toggleEnabled = $state(true);
	let activeTab = $state<'overview' | 'tokens' | 'usage'>('overview');

	const meltToggle = new Toggle({
		value: () => toggleEnabled,
		onValueChange: (v) => (toggleEnabled = v)
	});

	const meltTabs = new Tabs<'overview' | 'tokens' | 'usage'>({
		value: () => activeTab,
		onValueChange: (v) => (activeTab = v)
	});

	const roleOptions = [
		{ value: 'superadmin', label: 'Superadmin' },
		{ value: 'editor', label: 'Content Editor' },
		{ value: 'author', label: 'Author' },
		{ value: 'viewer', label: 'Read-only Viewer' }
	];

	type SampleRow = { name: string; slug: string; records: number; access: string };
	const tableRows: SampleRow[] = [
		{ name: 'Articles', slug: 'articles', records: 42, access: 'Public' },
		{ name: 'Products', slug: 'products', records: 128, access: 'Public' },
		{ name: 'Team Members', slug: 'team-members', records: 9, access: 'Restricted' }
	];
	const tableColumns: DataTableColumn<SampleRow>[] = [
		{ id: 'name', header: 'Collection', accessor: (r) => r.name, class: 'font-medium' },
		{ id: 'slug', header: 'Slug', accessor: (r) => r.slug, class: 'font-mono text-xs text-[var(--text-muted)]' },
		{ id: 'records', header: 'Records', accessor: (r) => r.records, align: 'right' },
		{ id: 'access', header: 'Access', accessor: (r) => r.access, align: 'right' }
	];

	let flipItems = $state([
		{ id: 1, label: 'Articles', type: 'content' },
		{ id: 2, label: 'Products', type: 'content' },
		{ id: 3, label: 'Authors', type: 'relation' },
		{ id: 4, label: 'Media Library', type: 'file' }
	]);

	function shuffleItems() {
		flipItems = [...flipItems].reverse().sort(() => Math.random() - 0.5);
	}

	function addFlipItem() {
		const nextId = Math.max(0, ...flipItems.map((i) => i.id)) + 1;
		flipItems = [{ id: nextId, label: `Collection #${nextId}`, type: 'group' }, ...flipItems];
	}

	function removeFlipItem(id: number) {
		flipItems = flipItems.filter((i) => i.id !== id);
	}

	const colorTokens = [
		{ name: 'Background', var: '--bg' },
		{ name: 'Surface', var: '--surface' },
		{ name: 'Surface Alt', var: '--surface-alt' },
		{ name: 'Border', var: '--border' },
		{ name: 'Brand', var: '--brand' },
		{ name: 'Brand Hover', var: '--brand-hover' },
		{ name: 'Success', var: '--success' },
		{ name: 'Warning', var: '--warning' },
		{ name: 'Danger', var: '--danger' },
		{ name: 'Info', var: '--info' }
	];

	const iconNames: IconName[] = [
		'dashboard',
		'collections',
		'users',
		'shield',
		'plus',
		'search',
		'edit',
		'trash',
		'settings',
		'database',
		'server',
		'code',
		'book',
		'palette',
		'lock',
		'check',
		'alert',
		'info',
		'external',
		'sun',
		'moon',
		'monitor'
	];

	const fieldBadges = [
		'text',
		'number',
		'select',
		'datepicker',
		'daterange',
		'image',
		'bool',
		'group',
		'repeater',
		'relation',
		'password'
	];
</script>

<svelte:head>
	<title>Design System | GoHeadless CMS</title>
</svelte:head>

<div class="flex flex-col gap-8">
	<PageHeader
		title="Design System"
		description="Tokens, typography, and reusable components powering the GoHeadless admin console."
	>
		{#snippet actions()}
			<Button variant="outline" size="sm" onclick={toggleTheme}>
				<Icon name={$theme === 'dark' ? 'moon' : $theme === 'light' ? 'sun' : 'monitor'} size={14} />
				Theme: {$theme}
			</Button>
		{/snippet}
	</PageHeader>

	<!-- Color Tokens -->
	<Card padding="md">
		{#snippet header()}
			<h2 class="text-sm font-semibold text-[var(--text-primary)]">Color Tokens</h2>
		{/snippet}
		<div class="grid grid-cols-2 gap-3 sm:grid-cols-3 md:grid-cols-5">
			{#each colorTokens as token}
				<div class="flex flex-col gap-2 rounded-lg border border-[var(--border)] p-2.5">
					<div
						class="h-12 w-full rounded-md border border-[var(--border)]"
						style="background: var({token.var});"
					></div>
					<div>
						<p class="text-xs font-medium text-[var(--text-primary)]">{token.name}</p>
						<p class="font-mono text-[10px] text-[var(--text-muted)]">var({token.var})</p>
					</div>
				</div>
			{/each}
		</div>
	</Card>

	<!-- Typography -->
	<Card padding="md">
		{#snippet header()}
			<h2 class="text-sm font-semibold text-[var(--text-primary)]">Typography</h2>
		{/snippet}
		<div class="flex flex-col gap-4">
			<div>
				<span class="section-title">Heading 1 · 24px / 600</span>
				<h1 class="mt-1">Schema-Driven Headless CMS</h1>
			</div>
			<div>
				<span class="section-title">Heading 2 · 20px / 600</span>
				<h2 class="mt-1">Collection Configuration</h2>
			</div>
			<div>
				<span class="section-title">Heading 3 · 16px / 600</span>
				<h3 class="mt-1">Field Access Policies</h3>
			</div>
			<div>
				<span class="section-title">Body · 14px / 400</span>
				<p class="mt-1 text-sm">
					Define structured content models and serve them through a unified Go + Bun SSR deployment.
				</p>
			</div>
			<div>
				<span class="section-title">Monospace · JetBrains Mono</span>
				<code class="mt-1 inline-block rounded-md border border-[var(--border)] bg-[var(--surface-alt)] px-2.5 py-1 font-mono text-xs text-[var(--text-primary)]">
					GET /api/v1/content/:slug
				</code>
			</div>
		</div>
	</Card>

	<!-- Buttons -->
	<Card padding="md">
		{#snippet header()}
			<h2 class="text-sm font-semibold text-[var(--text-primary)]">Buttons</h2>
		{/snippet}
		<div class="flex flex-col gap-5">
			<div class="flex flex-wrap items-center gap-2.5">
				<Button variant="primary">Primary</Button>
				<Button variant="secondary">Secondary</Button>
				<Button variant="outline">Outline</Button>
				<Button variant="ghost">Ghost</Button>
				<Button variant="danger">Danger</Button>
				<Button variant="primary" loading>Loading</Button>
				<Button variant="secondary" disabled>Disabled</Button>
			</div>
			<div class="flex flex-wrap items-center gap-2.5">
				<Button size="sm">Small</Button>
				<Button size="md">Medium</Button>
				<Button size="lg">Large</Button>
				<Button size="md">
					<Icon name="plus" size={16} />
					With Icon
				</Button>
			</div>
		</div>
	</Card>

	<!-- Inputs -->
	<Card padding="md">
		{#snippet header()}
			<h2 class="text-sm font-semibold text-[var(--text-primary)]">Form Inputs</h2>
		{/snippet}
		<div class="grid grid-cols-1 gap-4 md:grid-cols-3">
			<Input
				label="Collection Name"
				placeholder="e.g. Blog Posts"
				description="Displayed in the admin sidebar."
				required
				bind:value={sampleText}
			/>
			<Input
				label="API Slug"
				placeholder="blog-posts"
				error="Slug is already in use."
			/>
			<Input
				label="Disabled Field"
				value="Read-only value"
				disabled
			/>
		</div>
	</Card>

	<!-- Badges -->
	<Card padding="md">
		{#snippet header()}
			<h2 class="text-sm font-semibold text-[var(--text-primary)]">Badges</h2>
		{/snippet}
		<div class="flex flex-col gap-4">
			<div class="flex flex-wrap items-center gap-2">
				<Badge variant="default">Default</Badge>
				<Badge variant="brand">Brand</Badge>
				<Badge variant="success">Healthy</Badge>
				<Badge variant="warning">Pending</Badge>
				<Badge variant="danger">Error</Badge>
				<Badge variant="info">Info</Badge>
			</div>
			<div>
				<span class="section-title mb-2 block">Field Types</span>
				<div class="flex flex-wrap items-center gap-2">
					{#each fieldBadges as ft}
						<Badge type={ft} />
					{/each}
				</div>
			</div>
		</div>
	</Card>

	<!-- Feedback & Overlays -->
	<Card padding="md">
		{#snippet header()}
			<h2 class="text-sm font-semibold text-[var(--text-primary)]">Feedback, Modal & Spinners</h2>
		{/snippet}
		<div class="flex flex-wrap items-center gap-3">
			<Button variant="secondary" size="sm" onclick={() => toast.success('Saved successfully')}>
				Success Toast
			</Button>
			<Button variant="secondary" size="sm" onclick={() => toast.error('Something went wrong')}>
				Error Toast
			</Button>
			<Button variant="secondary" size="sm" onclick={() => toast.info('Syncing collections…')}>
				Info Toast
			</Button>
			<Button variant="outline" size="sm" onclick={() => (modalOpen = true)}>
				Open Modal
			</Button>
			<div class="ml-auto flex items-center gap-3">
				<Spinner size="sm" />
				<Spinner size="md" />
				<Spinner size="lg" />
			</div>
		</div>
	</Card>

	<!-- Melt UI Builders -->
	<Card padding="md">
		{#snippet header()}
			<div class="flex items-center justify-between gap-2">
				<h2 class="text-sm font-semibold text-[var(--text-primary)]">Melt UI Components</h2>
				<Badge variant="brand">melt v0.44</Badge>
			</div>
		{/snippet}
		<div class="grid grid-cols-1 gap-6 md:grid-cols-2">
			<Select
				label="Role (Melt Select Builder)"
				description="Supports keyboard navigation, typeahead, and ARIA attributes."
				options={roleOptions}
				bind:value={selectedRole}
			/>

			<div class="flex flex-col gap-1.5">
				<span class="text-xs font-medium text-[var(--text-primary)]">Toggle Builder</span>
				<div class="flex h-9 items-center gap-3">
					<button
						{...meltToggle.trigger}
						type="button"
						class="inline-flex h-9 cursor-pointer items-center gap-2 rounded-lg border px-3.5 text-sm font-medium transition-colors {meltToggle.value
							? 'border-[var(--brand)] bg-[var(--brand-light)] text-[var(--brand)]'
							: 'border-[var(--border)] bg-[var(--surface)] text-[var(--text-secondary)] hover:bg-[var(--surface-alt)]'}"
					>
						<Icon name={meltToggle.value ? 'check' : 'x'} size={15} />
						{meltToggle.value ? 'SSR Enabled' : 'SSR Disabled'}
					</button>
					<span class="text-xs text-[var(--text-muted)]">
						aria-pressed="{meltToggle.value}"
					</span>
				</div>
			</div>

			<div class="md:col-span-2">
				<div
					{...meltTabs.triggerList}
					class="inline-flex gap-1 rounded-lg border border-[var(--border)] bg-[var(--surface-alt)] p-1"
				>
					{#each (['overview', 'tokens', 'usage'] as const) as tab}
						<button
							{...meltTabs.getTrigger(tab)}
							type="button"
							class="cursor-pointer rounded-md px-3 py-1.5 text-xs font-medium capitalize transition-colors {meltTabs.value === tab
								? 'bg-[var(--surface)] text-[var(--text-primary)] shadow-xs'
								: 'text-[var(--text-muted)] hover:text-[var(--text-primary)]'}"
						>
							{tab}
						</button>
					{/each}
				</div>

				<div class="mt-3 rounded-lg border border-[var(--border)] bg-[var(--surface)] p-4 text-sm text-[var(--text-secondary)]">
					{#if meltTabs.value === 'overview'}
						<div {...meltTabs.getContent('overview')} in:fade={{ duration: MOTION.fast }}>
							Headless Svelte 5 builders from <code class="font-mono text-xs">melt/builders</code> styled with GoHeadless design tokens.
						</div>
					{:else if meltTabs.value === 'tokens'}
						<div {...meltTabs.getContent('tokens')} in:fade={{ duration: MOTION.fast }}>
							All Melt triggers and popovers reuse <code class="font-mono text-xs">--surface</code>, <code class="font-mono text-xs">--border</code>, and <code class="font-mono text-xs">--brand</code> CSS variables.
						</div>
					{:else}
						<div {...meltTabs.getContent('usage')} in:fade={{ duration: MOTION.fast }}>
							Import <code class="font-mono text-xs">Select</code> from <code class="font-mono text-xs">$lib/shared</code> or compose any builder directly from <code class="font-mono text-xs">melt/builders</code>.
						</div>
					{/if}
				</div>
			</div>
		</div>
	</Card>

	<!-- Data Table -->
	<div class="flex flex-col gap-3">
		<div class="flex items-center justify-between">
			<h2 class="text-sm font-semibold text-[var(--text-primary)]">Data Table</h2>
			<Badge variant="brand">@humanspeak/svelte-headless-table v7</Badge>
		</div>
		<DataTable data={tableRows} columns={tableColumns} rowId={(r) => r.slug}>
			{#snippet footer()}
				<span>{tableRows.length} sample collections</span>
			{/snippet}
		</DataTable>
	</div>

	<!-- Motion & Transitions -->
	<Card padding="md">
		{#snippet header()}
			<div class="flex flex-wrap items-center justify-between gap-2">
				<h2 class="text-sm font-semibold text-[var(--text-primary)]">Motion & Transitions</h2>
				<div class="flex items-center gap-2">
					<Button variant="outline" size="sm" onclick={() => (showTransitions = !showTransitions)}>
						{showTransitions ? 'Hide' : 'Show'} Transitions
					</Button>
					<Button variant="secondary" size="sm" onclick={shuffleItems}>Shuffle List</Button>
					<Button variant="primary" size="sm" onclick={addFlipItem}>
						<Icon name="plus" size={14} /> Add
					</Button>
				</div>
			</div>
		{/snippet}
		<div class="flex flex-col gap-5">
			<div class="grid min-h-[76px] grid-cols-2 gap-3 sm:grid-cols-4">
				{#if showTransitions}
					<div
						transition:fade={{ duration: MOTION.base }}
						class="flex items-center justify-center rounded-lg border border-[var(--border)] bg-[var(--surface-alt)] p-4 text-xs font-medium text-[var(--text-primary)]"
					>
						fade
					</div>
					<div
						transition:fly={{ y: 12, duration: MOTION.base, easing: MOTION.easeOut }}
						class="flex items-center justify-center rounded-lg border border-[var(--border)] bg-[var(--surface-alt)] p-4 text-xs font-medium text-[var(--text-primary)]"
					>
						fly
					</div>
					<div
						transition:scale={{ start: 0.9, duration: MOTION.base, easing: MOTION.easeOut }}
						class="flex items-center justify-center rounded-lg border border-[var(--border)] bg-[var(--surface-alt)] p-4 text-xs font-medium text-[var(--text-primary)]"
					>
						scale
					</div>
					<div
						transition:slide={{ duration: MOTION.base, easing: MOTION.easeOut }}
						class="flex items-center justify-center rounded-lg border border-[var(--border)] bg-[var(--surface-alt)] p-4 text-xs font-medium text-[var(--text-primary)]"
					>
						slide
					</div>
				{/if}
			</div>

			<div>
				<span class="section-title mb-2 block">Reorderable List · animate:flip</span>
				<div class="flex flex-col gap-2">
					{#each flipItems as item (item.id)}
						<div
							animate:flip={{ duration: MOTION.base, easing: MOTION.easeOut }}
							in:fly={{ x: -12, duration: MOTION.fast, easing: MOTION.easeOut }}
							out:scale={{ start: 0.95, duration: MOTION.fast }}
							class="flex items-center justify-between rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3.5 py-2.5 text-sm"
						>
							<div class="flex items-center gap-2.5">
								<span class="font-medium text-[var(--text-primary)]">{item.label}</span>
								<Badge type={item.type} />
							</div>
							<button
								type="button"
								onclick={() => removeFlipItem(item.id)}
								class="cursor-pointer rounded-md p-1 text-[var(--text-muted)] transition-colors hover:bg-[var(--danger-bg)] hover:text-[var(--danger)]"
								aria-label="Remove {item.label}"
							>
								<Icon name="x" size={14} />
							</button>
						</div>
					{/each}
				</div>
			</div>
		</div>
	</Card>

	<!-- Empty State -->
	<EmptyState
		title="No records found"
		description="Create your first record to start populating this collection via the API."
		icon="layers"
	>
		<Button variant="primary" size="sm">
			<Icon name="plus" size={14} />
			Create Record
		</Button>
	</EmptyState>

	<!-- Icons -->
	<Card padding="md">
		{#snippet header()}
			<h2 class="text-sm font-semibold text-[var(--text-primary)]">Icons</h2>
		{/snippet}
		<div class="grid grid-cols-4 gap-2 sm:grid-cols-6 md:grid-cols-11">
			{#each iconNames as name}
				<div
					class="flex flex-col items-center gap-1.5 rounded-lg border border-[var(--border)] p-3 text-[var(--text-secondary)] transition-colors hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)]"
				>
					<Icon {name} size={18} />
					<span class="truncate text-[10px] text-[var(--text-muted)]">{name}</span>
				</div>
			{/each}
		</div>
	</Card>
</div>

<Modal bind:open={modalOpen} title="Example Modal" size="sm">
	<p class="text-sm text-[var(--text-secondary)]">
		Modals use the native <code class="font-mono text-xs">&lt;dialog&gt;</code> element with
		consistent borders, header, backdrop blur, and footer actions.
	</p>
	{#snippet footer()}
		<Button variant="ghost" size="sm" onclick={() => (modalOpen = false)}>Cancel</Button>
		<Button variant="primary" size="sm" onclick={() => (modalOpen = false)}>Confirm</Button>
	{/snippet}
</Modal>
