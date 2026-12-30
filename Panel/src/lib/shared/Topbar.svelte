<script lang="ts">
	import { Avatar, Popover } from 'melt/builders';
	import { fade, fly } from 'svelte/transition';
	import { page } from '$app/state';
	import { theme, toggleTheme } from '$lib/stores/theme';
	import { auth } from '$lib/stores/auth';
	import { systemSettings } from '$lib/stores/settings';
	import { goto } from '$app/navigation';
	import Icon from './Icon.svelte';
	import { MOTION } from './motion';

	interface Props {
		onmenuclick?: () => void;
	}
	let { onmenuclick }: Props = $props();

	let breadcrumbs = $derived.by(() => {
		const parts = page.url.pathname.split('/').filter(Boolean);
		const crumbs: { label: string; href: string }[] = [{ label: 'Home', href: '/' }];
		let path = '';
		for (const part of parts) {
			path += `/${part}`;
			crumbs.push({
				label: part.charAt(0).toUpperCase() + part.slice(1).replace(/-/g, ' '),
				href: path
			});
		}
		return crumbs;
	});

	const userPopover = new Popover({
		forceVisible: true,
		closeOnEscape: true,
		closeOnOutsideClick: true
	});

	const avatar = new Avatar();

	function handleLogout() {
		userPopover.open = false;
		auth.logout();
		goto('/login');
	}

	function getInitials(name: string) {
		return name
			.split(/[_\s-]/)
			.filter(Boolean)
			.map((n) => n[0].toUpperCase())
			.join('')
			.slice(0, 2);
	}
</script>

<header
	class="sticky top-0 z-30 flex shrink-0 items-center justify-between gap-2 border-b border-[var(--border)] bg-[var(--surface)]/85 px-3 backdrop-blur-md sm:px-4 lg:px-6"
	style="height: var(--topbar-height);"
>
	<!-- Left: Mobile Menu + Breadcrumbs -->
	<div class="flex min-w-0 items-center gap-2">
		{#if onmenuclick}
			<button
				type="button"
				onclick={onmenuclick}
				class="flex h-8 w-8 shrink-0 cursor-pointer items-center justify-center rounded-lg border border-[var(--border)] bg-[var(--surface)] text-[var(--text-secondary)] transition-colors hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)] lg:hidden"
				aria-label="Open navigation menu"
			>
				<Icon name="menu" size={16} />
			</button>
		{/if}
		<nav aria-label="Breadcrumb" class="flex min-w-0 items-center gap-1.5 text-sm sm:gap-2">
			{#each breadcrumbs as crumb, i}
				{@const isLast = i === breadcrumbs.length - 1}
				{@const isMiddle = i > 0 && !isLast}
				{#if i > 0}
					<Icon
						name="chevron-right"
						size={14}
						class="shrink-0 text-[var(--text-muted)] opacity-60 {isMiddle ? 'hidden sm:inline' : ''}"
					/>
				{/if}
				{#if isLast}
					<span class="truncate font-semibold text-[var(--text-primary)]">{crumb.label}</span>
				{:else}
					<a
						href={crumb.href}
						class="truncate text-[var(--text-muted)] transition-colors hover:text-[var(--text-primary)] {isMiddle
							? 'hidden sm:inline'
							: ''}"
					>
						{crumb.label}
					</a>
				{/if}
			{/each}
		</nav>
	</div>

	<!-- Right: Actions -->
	<div class="flex shrink-0 items-center gap-2">
		{#if $systemSettings.enable_api_docs}
			<a
				href="/docs/"
				target="_blank"
				rel="noopener"
				class="hidden h-8 items-center gap-1.5 rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 text-xs font-medium text-[var(--text-secondary)] transition-colors hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)] md:inline-flex"
			>
				<Icon name="code" size={14} />
				<span>API Docs</span>
				<Icon name="external" size={12} class="opacity-60" />
			</a>
		{/if}

		{#if $systemSettings.theme.allow_user_theme_override}
			<button
				type="button"
				onclick={toggleTheme}
				class="flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg border border-[var(--border)] bg-[var(--surface)] text-[var(--text-secondary)] transition-colors hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)]"
				title="Theme: {$theme}"
				aria-label="Toggle theme"
			>
				{#if $theme === 'dark'}
					<Icon name="moon" size={15} />
				{:else if $theme === 'light'}
					<Icon name="sun" size={15} />
				{:else}
					<Icon name="monitor" size={15} />
				{/if}
			</button>
		{/if}

		<div class="relative">
			<button
				{...userPopover.trigger}
				type="button"
				class="flex h-8 cursor-pointer items-center gap-2 rounded-lg border border-[var(--border)] bg-[var(--surface)] pl-1.5 pr-2.5 transition-colors hover:bg-[var(--surface-alt)]"
			>
				<span
					{...avatar.fallback}
					class="flex h-6 w-6 items-center justify-center rounded-md bg-[var(--brand)] text-[11px] font-semibold text-white"
				>
					{getInitials($auth.user?.username || 'U')}
				</span>
				<span class="hidden text-xs font-medium text-[var(--text-primary)] sm:inline">
					{$auth.user?.username}
				</span>
				<Icon
					name="chevron-down"
					size={13}
					class="text-[var(--text-muted)] transition-transform duration-150 {userPopover.open
						? 'rotate-180'
						: ''}"
				/>
			</button>

			{#if userPopover.open}
				<div
					{...userPopover.content}
					in:fly={{ y: -6, duration: MOTION.fast, easing: MOTION.easeOut }}
					out:fade={{ duration: 100 }}
					class="z-50 mt-2 w-56 max-w-[calc(100vw-2rem)] rounded-xl border border-[var(--border)] bg-[var(--surface)] p-1.5 shadow-lg"
				>
					<div class="px-3 py-2">
						<p class="truncate text-sm font-semibold text-[var(--text-primary)]">
							{$auth.user?.username}
						</p>
						<p class="text-xs text-[var(--text-muted)]">
							{$auth.user?.is_initial_admin ? 'Superadmin' : 'Staff'}
						</p>
					</div>

					<div class="my-1 h-px bg-[var(--border)]"></div>

					<a
						href="/design-system"
						onclick={() => (userPopover.open = false)}
						class="flex w-full items-center gap-2.5 rounded-lg px-3 py-2 text-sm text-[var(--text-secondary)] transition-colors hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)]"
					>
						<Icon name="palette" size={15} />
						<span>Design System</span>
					</a>

					<button
						type="button"
						onclick={handleLogout}
						class="flex w-full cursor-pointer items-center gap-2.5 rounded-lg px-3 py-2 text-sm text-[var(--danger)] transition-colors hover:bg-[var(--danger-bg)]"
					>
						<Icon name="logout" size={15} />
						<span>Sign Out</span>
					</button>
				</div>
			{/if}
		</div>
	</div>
</header>
