<script lang="ts">
	import { flip } from 'svelte/animate';
	import { fade, slide } from 'svelte/transition';
	import { Collapsible } from 'melt/builders';
	import { page } from '$app/state';
	import { collectionsStore } from '$lib/stores/collections';
	import { auth } from '$lib/stores/auth';
	import Icon, { type IconName } from './Icon.svelte';
	import { MOTION } from './motion';

	interface Props {
		collapsed?: boolean;
		mobileOpen?: boolean;
	}
	let { collapsed = $bindable(false), mobileOpen = $bindable(false) }: Props = $props();

	let collections = $derived($collectionsStore);
	const collectionsSection = new Collapsible({ open: true });

	// Close mobile drawer on route change
	$effect(() => {
		page.url.pathname;
		mobileOpen = false;
	});

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && mobileOpen) {
			mobileOpen = false;
		}
	}

	function closeMobile() {
		mobileOpen = false;
	}

	const navItems: { href: string; icon: IconName; label: string }[] = [
		{ href: '/', icon: 'dashboard', label: 'Dashboard' },
		{ href: '/collections', icon: 'collections', label: 'Collections' }
	];

	const adminItems: { href: string; icon: IconName; label: string }[] = [
		{ href: '/admin/users', icon: 'users', label: 'Users' },
		{ href: '/admin/roles', icon: 'shield', label: 'Roles' }
	];

	function isActive(href: string) {
		if (href === '/') return page.url.pathname === '/';
		return page.url.pathname.startsWith(href);
	}
</script>

<svelte:window onkeydown={handleKeydown} />

{#if mobileOpen}
	<button
		type="button"
		transition:fade={{ duration: 150 }}
		class="fixed inset-0 z-40 cursor-pointer bg-slate-950/50 backdrop-blur-[2px] lg:hidden"
		aria-label="Close navigation menu"
		onclick={closeMobile}
	></button>
{/if}

<aside
	class="fixed inset-y-0 left-0 z-50 flex flex-col border-r border-[var(--border)] bg-[var(--surface)] transition-[width,transform] duration-200 lg:z-40 lg:translate-x-0 {mobileOpen
		? 'translate-x-0 shadow-xl'
		: '-translate-x-full'} {collapsed
		? 'w-[var(--sidebar-width)] lg:w-[var(--sidebar-collapsed-width)]'
		: 'w-[var(--sidebar-width)]'}"
>
	<!-- Brand -->
	<div
		class="flex shrink-0 items-center justify-between border-b border-[var(--border)] {collapsed
			? 'gap-3 px-5 lg:justify-center lg:px-0'
			: 'gap-3 px-5'}"
		style="height: var(--topbar-height);"
	>
		<div class="flex min-w-0 items-center gap-3">
			<div
				class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-[var(--brand)] text-xs font-bold tracking-tight text-white shadow-sm"
			>
				GH
			</div>
			<div class="flex min-w-0 flex-col leading-tight {collapsed ? 'lg:hidden' : ''}">
				<span class="truncate text-sm font-semibold text-[var(--text-primary)]">GoHeadless</span>
				<span class="text-[11px] text-[var(--text-muted)]">Admin Console</span>
			</div>
		</div>
		<button
			type="button"
			onclick={closeMobile}
			class="flex h-8 w-8 shrink-0 cursor-pointer items-center justify-center rounded-lg text-[var(--text-muted)] transition-colors hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)] lg:hidden"
			aria-label="Close navigation menu"
		>
			<Icon name="x" size={16} />
		</button>
	</div>

	<!-- Primary Navigation -->
	<div class="flex flex-1 flex-col overflow-y-auto px-3 py-4">
		<nav class="flex flex-col gap-1">
			{#each navItems as item}
				{@const active = isActive(item.href)}
				<a
					href={item.href}
					title={collapsed ? item.label : undefined}
					class="flex h-9 items-center rounded-lg text-sm font-medium transition-colors {collapsed
						? 'justify-center px-0'
						: 'gap-2.5 px-3'} {active
						? 'bg-[var(--brand-light)] text-[var(--brand)]'
						: 'text-[var(--text-secondary)] hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)]'}"
				>
					<Icon name={item.icon} size={17} />
					{#if !collapsed}
						<span class="truncate">{item.label}</span>
					{/if}
				</a>
			{/each}
		</nav>

		<!-- Management -->
		{#if $auth.user?.is_initial_admin}
			<div class="mt-6">
				{#if !collapsed}
					<div class="section-title mb-2 px-3">Management</div>
				{/if}
				<nav class="flex flex-col gap-1">
					{#each adminItems as item}
						{@const active = isActive(item.href)}
						<a
							href={item.href}
							title={collapsed ? item.label : undefined}
							class="flex h-9 items-center rounded-lg text-sm font-medium transition-colors {collapsed
								? 'justify-center px-0'
								: 'gap-2.5 px-3'} {active
								? 'bg-[var(--brand-light)] text-[var(--brand)]'
								: 'text-[var(--text-secondary)] hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)]'}"
						>
							<Icon name={item.icon} size={17} />
							{#if !collapsed}
								<span class="truncate">{item.label}</span>
							{/if}
						</a>
					{/each}
				</nav>
			</div>
		{/if}

		<!-- Collections quick access -->
		{#if !collapsed}
			<div transition:slide={{ duration: MOTION.base, easing: MOTION.easeOut }} class="mt-6 flex min-h-0 flex-1 flex-col">
				<div class="mb-2 flex items-center justify-between px-3">
					<button
						{...collectionsSection.trigger}
						type="button"
						class="section-title flex cursor-pointer items-center gap-1 transition-colors hover:text-[var(--text-primary)]"
					>
						<Icon
							name="chevron-down"
							size={12}
							class="transition-transform duration-150 {collectionsSection.open ? '' : '-rotate-90'}"
						/>
						<span>Content</span>
					</button>
					<a
						href="/collections/new"
						title="New Collection"
						class="flex h-5 w-5 items-center justify-center rounded text-[var(--text-muted)] transition-colors hover:bg-[var(--surface-alt)] hover:text-[var(--brand)]"
					>
						<Icon name="plus" size={14} />
					</a>
				</div>
				{#if collectionsSection.open}
				<div
					{...collectionsSection.content}
					transition:slide={{ duration: MOTION.fast, easing: MOTION.easeOut }}
					class="flex flex-col gap-0.5 overflow-y-auto"
				>
					{#each collections as col (col.slug)}
						{@const active = page.url.pathname.startsWith(`/content/${col.slug}`)}
						<a
							animate:flip={{ duration: MOTION.base, easing: MOTION.easeOut }}
							in:fade={{ duration: MOTION.fast }}
							href="/content/{col.slug}"
							class="flex h-8 items-center gap-2 rounded-lg px-3 text-sm transition-colors {active
								? 'bg-[var(--brand-light)] font-medium text-[var(--brand)]'
								: 'text-[var(--text-secondary)] hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)]'}"
						>
							<span
								class="h-1.5 w-1.5 shrink-0 rounded-full {active
									? 'bg-[var(--brand)]'
									: 'bg-[var(--border-strong)]'}"
							></span>
							<span class="truncate">{col.name}</span>
						</a>
					{:else}
						<p class="px-3 py-1.5 text-xs text-[var(--text-muted)]">No collections yet</p>
					{/each}
				</div>
				{/if}
			</div>
		{/if}
	</div>

	<!-- Footer -->
	<div class="flex shrink-0 flex-col gap-1 border-t border-[var(--border)] p-3">
		<a
			href="/design-system"
			title={collapsed ? 'Design System' : undefined}
			class="flex h-9 items-center rounded-lg text-sm font-medium transition-colors {collapsed
				? 'justify-center px-0'
				: 'gap-2.5 px-3'} {isActive('/design-system')
				? 'bg-[var(--brand-light)] text-[var(--brand)]'
				: 'text-[var(--text-secondary)] hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)]'}"
		>
			<Icon name="palette" size={17} />
			{#if !collapsed}
				<span class="truncate">Design System</span>
			{/if}
		</a>
		<button
			type="button"
			onclick={() => (collapsed = !collapsed)}
			class="hidden h-9 w-full cursor-pointer items-center rounded-lg text-sm font-medium text-[var(--text-muted)] transition-colors hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)] lg:flex {collapsed
				? 'justify-center px-0'
				: 'gap-2.5 px-3'}"
			title={collapsed ? 'Expand sidebar' : 'Collapse sidebar'}
		>
			<Icon name={collapsed ? 'chevron-right' : 'chevron-left'} size={17} />
			{#if !collapsed}
				<span>Collapse</span>
			{/if}
		</button>
	</div>
</aside>
