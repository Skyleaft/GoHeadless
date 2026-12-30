<script lang="ts">
	import '../app.css';
	import { onMount, type Snippet } from 'svelte';
	import { fly } from 'svelte/transition';
	import { page } from '$app/state';
	import { app } from '$lib/app.svelte';
	import { systemSettings } from '$lib/stores/settings';
	import { MOTION } from '$lib/shared/motion';
	import Sidebar from '$lib/shared/Sidebar.svelte';
	import Topbar from '$lib/shared/Topbar.svelte';
	import Toast from '$lib/shared/Toast.svelte';
	import Spinner from '$lib/shared/Spinner.svelte';

	let { children }: { children: Snippet } = $props();
	let sidebarCollapsed = $state(false);
	let mobileMenuOpen = $state(false);

	onMount(() => {
		app.initialize().then(() => {
			if ($systemSettings.theme.sidebar_default_collapsed) {
				sidebarCollapsed = true;
			}
		});
	});
</script>

<svelte:head>
	<title>{$systemSettings.site.site_name || 'GoHeadless'} — {$systemSettings.site.tagline || 'Admin Console'}</title>
</svelte:head>

{#if !app.isInitialLoaded && !app.isAuthPage}
	<div class="fixed inset-0 z-[9999] flex flex-col items-center justify-center gap-3 bg-[var(--bg)]">
		<div class="flex h-10 w-10 items-center justify-center rounded-xl bg-[var(--brand)] text-sm font-bold text-white shadow-sm">
			GH
		</div>
		<Spinner size="sm" />
	</div>
{:else if app.isAuthPage}
	<main class="min-h-screen bg-[var(--bg)]">
		{@render children()}
	</main>
{:else}
	<div class="app-shell bg-[var(--bg)]">
		<Sidebar bind:collapsed={sidebarCollapsed} bind:mobileOpen={mobileMenuOpen} />

		<div
			class="main-content transition-[margin-left] duration-200 {sidebarCollapsed
				? 'lg:ml-[var(--sidebar-collapsed-width)]'
				: 'lg:ml-[var(--sidebar-width)]'}"
		>
			<Topbar onmenuclick={() => (mobileMenuOpen = true)} />
			<main class="page-content">
				<div class="mx-auto w-full max-w-7xl">
					{#key page.url.pathname}
						<div in:fly={{ y: 6, duration: MOTION.base, easing: MOTION.easeOut }}>
							{@render children()}
						</div>
					{/key}
				</div>
			</main>
		</div>
	</div>
{/if}

<Toast />
