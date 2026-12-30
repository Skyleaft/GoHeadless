<script lang="ts">
	import { onMount } from 'svelte';
	import { Tabs } from 'melt/builders';
	import { fade } from 'svelte/transition';
	import { settingsApi } from '$lib/api/settings';
	import { uploadApi } from '$lib/api/upload';
	import { getFileUrl } from '$lib/utils/path';
	import { applyThemeSettings, systemSettings } from '$lib/stores/settings';
	import { toast } from '$lib/stores/toast';
	import {
		BRAND_COLOR_PRESETS,
		DEFAULT_SYSTEM_SETTINGS,
		type BorderRadiusPreset,
		type SystemSettings,
		type ThemeMode
	} from '$lib/types/settings';
	import {
		Badge,
		Button,
		Card,
		ConfirmDialog,
		Icon,
		Input,
		PageHeader,
		Select,
		Spinner,
		TagInput
	} from '$lib/shared';

	type TabKey = 'general' | 'theme' | 'api' | 'media' | 'security';

	let activeTab = $state<TabKey>('general');
	let loading = $state(true);
	let saving = $state(false);
	let uploadingLogo = $state(false);
	let resetDialogOpen = $state(false);
	let resetting = $state(false);

	let form = $state<SystemSettings>(structuredClone(DEFAULT_SYSTEM_SETTINGS));
	let savedSnapshot = $state(JSON.stringify(DEFAULT_SYSTEM_SETTINGS));

	let isDirty = $derived(JSON.stringify(form) !== savedSnapshot);

	const tabs = new Tabs<TabKey>({
		value: () => activeTab,
		onValueChange: (v) => (activeTab = v)
	});

	const tabItems: { id: TabKey; label: string; icon: 'settings' | 'palette' | 'code' | 'layers' | 'shield' }[] = [
		{ id: 'general', label: 'General', icon: 'settings' },
		{ id: 'theme', label: 'Theme', icon: 'palette' },
		{ id: 'api', label: 'API & System', icon: 'code' },
		{ id: 'media', label: 'Media', icon: 'layers' },
		{ id: 'security', label: 'Security', icon: 'shield' }
	];

	const localeOptions = [
		{ value: 'en', label: 'English (en)' },
		{ value: 'id', label: 'Bahasa Indonesia (id)' },
		{ value: 'es', label: 'Español (es)' },
		{ value: 'fr', label: 'Français (fr)' },
		{ value: 'de', label: 'Deutsch (de)' },
		{ value: 'ja', label: '日本語 (ja)' }
	];

	const timezoneOptions = [
		{ value: 'UTC', label: 'UTC' },
		{ value: 'Asia/Jakarta', label: 'Asia/Jakarta (WIB)' },
		{ value: 'Asia/Singapore', label: 'Asia/Singapore (SGT)' },
		{ value: 'Asia/Tokyo', label: 'Asia/Tokyo (JST)' },
		{ value: 'Europe/London', label: 'Europe/London (GMT/BST)' },
		{ value: 'Europe/Berlin', label: 'Europe/Berlin (CET)' },
		{ value: 'America/New_York', label: 'America/New_York (EST/EDT)' },
		{ value: 'America/Los_Angeles', label: 'America/Los_Angeles (PST/PDT)' }
	];

	const themeModes: { value: ThemeMode; label: string; desc: string; icon: 'sun' | 'moon' | 'monitor' }[] = [
		{ value: 'light', label: 'Light', desc: 'Bright surface for daytime', icon: 'sun' },
		{ value: 'dark', label: 'Dark', desc: 'Low-glare dark workspace', icon: 'moon' },
		{ value: 'system', label: 'System', desc: 'Follow OS preference', icon: 'monitor' }
	];

	const radiusOptions: { value: BorderRadiusPreset; label: string; preview: string }[] = [
		{ value: 'sm', label: 'Sharp', preview: 'rounded-sm' },
		{ value: 'md', label: 'Subtle', preview: 'rounded-md' },
		{ value: 'lg', label: 'Balanced', preview: 'rounded-lg' },
		{ value: 'xl', label: 'Soft', preview: 'rounded-xl' }
	];

	let logoInput: HTMLInputElement | undefined = $state();

	onMount(async () => {
		try {
			const data = await settingsApi.get();
			form = data;
			savedSnapshot = JSON.stringify(data);
		} catch (err: any) {
			toast.error(err.message || 'Failed to load system configuration');
		} finally {
			loading = false;
		}
	});

	// Live preview theme changes as the user adjusts color / border radius
	$effect(() => {
		if (!loading) {
			applyThemeSettings(form.theme);
		}
	});

	async function handleLogoUpload(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file) return;
		uploadingLogo = true;
		try {
			const res = await uploadApi.upload(file);
			form.site.logo_url = res.path;
			toast.success('Logo uploaded — save to apply');
		} catch (err: any) {
			toast.error(err.message || 'Failed to upload logo');
		} finally {
			uploadingLogo = false;
			input.value = '';
		}
	}

	async function handleSave() {
		saving = true;
		try {
			const updated = await settingsApi.update(form);
			form = updated;
			savedSnapshot = JSON.stringify(updated);
			systemSettings.applyFromFull(updated);
			toast.success('System configuration saved');
		} catch (err: any) {
			toast.error(err.message || 'Failed to save configuration');
		} finally {
			saving = false;
		}
	}

	async function handleReset() {
		resetting = true;
		try {
			const def = await settingsApi.reset();
			form = def;
			savedSnapshot = JSON.stringify(def);
			systemSettings.applyFromFull(def);
			toast.success('Configuration reset to defaults');
		} catch (err: any) {
			toast.error(err.message || 'Failed to reset configuration');
		} finally {
			resetting = false;
			resetDialogOpen = false;
		}
	}
</script>

<svelte:head>
	<title>System Configuration | {form.site.site_name || 'GoHeadless'}</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<PageHeader
		title="System Configuration"
		description="Configure global web settings, theme appearance, API defaults, media limits, and security policies."
	>
		{#snippet actions()}
			{#if isDirty}
				<Badge variant="warning">Unsaved changes</Badge>
			{/if}
			<Button variant="outline" size="sm" onclick={() => (resetDialogOpen = true)} disabled={loading || saving}>
				Reset Defaults
			</Button>
			<Button variant="primary" size="sm" onclick={handleSave} loading={saving} disabled={loading || !isDirty}>
				<Icon name="check" size={14} />
				Save Changes
			</Button>
		{/snippet}
	</PageHeader>

	{#if loading}
		<div class="card flex flex-col items-center justify-center gap-3 py-20">
			<Spinner size="lg" />
			<p class="text-sm text-[var(--text-muted)]">Loading system configuration…</p>
		</div>
	{:else}
		<!-- Tabs -->
		<div
			{...tabs.triggerList}
			class="inline-flex w-full gap-1 overflow-x-auto rounded-xl border border-[var(--border)] bg-[var(--surface-alt)] p-1 sm:w-fit"
		>
			{#each tabItems as item (item.id)}
				<button
					{...tabs.getTrigger(item.id)}
					type="button"
					class="inline-flex shrink-0 cursor-pointer items-center gap-2 rounded-lg px-3.5 py-2 text-sm font-medium whitespace-nowrap text-[var(--text-muted)] transition-colors hover:text-[var(--text-primary)] data-[active]:bg-[var(--surface)] data-[active]:text-[var(--text-primary)] data-[active]:shadow-xs"
				>
					<Icon name={item.icon} size={15} />
					<span>{item.label}</span>
				</button>
			{/each}
		</div>

		<!-- Tab Panels -->
		<div class="flex flex-col gap-6">
			{#if activeTab === 'general'}
				<div in:fade={{ duration: 150 }} class="grid grid-cols-1 gap-6 lg:grid-cols-3">
					<Card padding="lg" class="lg:col-span-2">
						{#snippet header()}
							<h2 class="text-sm font-semibold text-[var(--text-primary)]">Site Identity</h2>
							<p class="mt-0.5 text-xs text-[var(--text-muted)]">
								Displayed across the admin console, login page, and browser title.
							</p>
						{/snippet}

						<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
							<Input
								id="site-name"
								label="Site Name"
								placeholder="GoHeadless"
								required
								bind:value={form.site.site_name}
							/>
							<Input
								id="site-tagline"
								label="Tagline"
								placeholder="Admin Console"
								bind:value={form.site.tagline}
							/>
							<Input
								id="site-url"
								label="Public Site URL"
								type="url"
								placeholder="https://cms.example.com"
								bind:value={form.site.site_url}
							/>
							<Input
								id="support-email"
								label="Support Email"
								type="email"
								placeholder="support@example.com"
								bind:value={form.site.support_email}
							/>
							<Select
								id="default-locale"
								label="Default Locale"
								options={localeOptions}
								bind:value={form.site.default_locale}
							/>
							<Select
								id="timezone"
								label="Timezone"
								options={timezoneOptions}
								bind:value={form.site.timezone}
							/>
							<div class="sm:col-span-2">
								<Input
									id="footer-text"
									label="Footer Text"
									placeholder="© 2026 My Company. All rights reserved."
									bind:value={form.site.footer_text}
								/>
							</div>
						</div>
					</Card>

					<Card padding="lg">
						{#snippet header()}
							<h2 class="text-sm font-semibold text-[var(--text-primary)]">Brand Assets</h2>
							<p class="mt-0.5 text-xs text-[var(--text-muted)]">
								Upload a custom logo or specify a favicon URL.
							</p>
						{/snippet}

						<div class="flex flex-col gap-5">
							<div class="flex flex-col gap-2">
								<span class="text-xs font-medium text-[var(--text-secondary)]">Logo</span>
								<div class="flex items-center gap-3 rounded-xl border border-[var(--border)] bg-[var(--surface-alt)] p-3">
									{#if form.site.logo_url}
										<img
											src={getFileUrl(form.site.logo_url)}
											alt="Site logo"
											class="h-12 w-12 rounded-lg border border-[var(--border)] bg-[var(--surface)] object-contain p-1"
										/>
									{:else}
										<div class="flex h-12 w-12 shrink-0 items-center justify-center rounded-lg bg-[var(--brand)] text-sm font-bold text-white">
											{(form.site.site_name || 'GH').slice(0, 2).toUpperCase()}
										</div>
									{/if}
									<div class="flex flex-wrap items-center gap-2">
										<Button
											variant="outline"
											size="sm"
											loading={uploadingLogo}
											onclick={() => logoInput?.click()}
										>
											Upload
										</Button>
										{#if form.site.logo_url}
											<Button
												variant="ghost"
												size="sm"
												onclick={() => (form.site.logo_url = '')}
											>
												Remove
											</Button>
										{/if}
									</div>
								</div>
								<input
									bind:this={logoInput}
									type="file"
									accept="image/*"
									class="sr-only"
									onchange={handleLogoUpload}
								/>
							</div>

							<Input
								id="favicon-url"
								label="Favicon URL"
								placeholder="/favicon.svg"
								bind:value={form.site.favicon_url}
							/>
						</div>
					</Card>
				</div>
			{:else if activeTab === 'theme'}
				<div in:fade={{ duration: 150 }} class="grid grid-cols-1 gap-6 lg:grid-cols-3">
					<Card padding="lg" class="lg:col-span-2">
						{#snippet header()}
							<h2 class="text-sm font-semibold text-[var(--text-primary)]">Theme & Appearance</h2>
							<p class="mt-0.5 text-xs text-[var(--text-muted)]">
								Changes preview immediately across the console. Click Save Changes to persist.
							</p>
						{/snippet}

						<div class="flex flex-col gap-6">
							<!-- Default Theme Mode -->
							<div class="flex flex-col gap-2">
								<span class="text-xs font-medium text-[var(--text-secondary)]">Default Color Mode</span>
								<div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
									{#each themeModes as mode (mode.value)}
										<button
											type="button"
											onclick={() => (form.theme.default_mode = mode.value)}
											class="flex cursor-pointer flex-col items-start gap-2 rounded-xl border p-3.5 text-left transition-all {form.theme.default_mode === mode.value
												? 'border-[var(--brand)] bg-[var(--brand-subtle)] ring-2 ring-[var(--brand)]/20'
												: 'border-[var(--border)] bg-[var(--surface)] hover:border-[var(--border-strong)] hover:bg-[var(--surface-alt)]'}"
										>
											<div class="flex h-8 w-8 items-center justify-center rounded-lg {form.theme.default_mode === mode.value ? 'bg-[var(--brand)] text-white' : 'bg-[var(--surface-alt)] text-[var(--text-secondary)]'}">
												<Icon name={mode.icon} size={16} />
											</div>
											<div>
												<div class="text-sm font-medium text-[var(--text-primary)]">{mode.label}</div>
												<div class="text-xs text-[var(--text-muted)]">{mode.desc}</div>
											</div>
										</button>
									{/each}
								</div>
							</div>

							<!-- Primary Brand Color -->
							<div class="flex flex-col gap-2.5">
								<span class="text-xs font-medium text-[var(--text-secondary)]">Primary Brand Color</span>
								<div class="flex flex-wrap items-center gap-2">
									{#each BRAND_COLOR_PRESETS as preset (preset.value)}
										<button
											type="button"
											title={preset.label}
											aria-label={preset.label}
											onclick={() => (form.theme.primary_color = preset.value)}
											class="flex h-9 w-9 cursor-pointer items-center justify-center rounded-lg border-2 transition-transform hover:scale-105 {form.theme.primary_color.toLowerCase() === preset.value
												? 'border-[var(--text-primary)] scale-105'
												: 'border-transparent'}"
											style="background-color: {preset.value}"
										>
											{#if form.theme.primary_color.toLowerCase() === preset.value}
												<Icon name="check" size={14} class="text-white" />
											{/if}
										</button>
									{/each}
								</div>
								<div class="flex max-w-xs items-center gap-2.5 pt-1">
									<input
										type="color"
										bind:value={form.theme.primary_color}
										class="h-9 w-14 cursor-pointer rounded-lg border border-[var(--border)] bg-[var(--surface)] p-1"
										aria-label="Custom brand color"
									/>
									<input
										type="text"
										bind:value={form.theme.primary_color}
										placeholder="#0d9488"
										class="h-9 flex-1 font-mono text-sm"
									/>
								</div>
							</div>

							<!-- Border Radius -->
							<div class="flex flex-col gap-2">
								<span class="text-xs font-medium text-[var(--text-secondary)]">Corner Radius</span>
								<div class="grid grid-cols-2 gap-2.5 sm:grid-cols-4">
									{#each radiusOptions as opt (opt.value)}
										<button
											type="button"
											onclick={() => (form.theme.border_radius = opt.value)}
											class="flex cursor-pointer flex-col items-center gap-2 rounded-xl border p-3 transition-all {form.theme.border_radius === opt.value
												? 'border-[var(--brand)] bg-[var(--brand-subtle)] text-[var(--brand)]'
												: 'border-[var(--border)] bg-[var(--surface)] text-[var(--text-secondary)] hover:bg-[var(--surface-alt)]'}"
										>
											<span class="h-6 w-10 border-2 border-current {opt.preview}"></span>
											<span class="text-xs font-medium">{opt.label}</span>
										</button>
									{/each}
								</div>
							</div>

							<!-- Layout toggles -->
							<div class="flex flex-col gap-3 border-t border-[var(--border)] pt-4">
								<label class="flex cursor-pointer items-center justify-between gap-4">
									<div>
										<div class="text-sm font-medium text-[var(--text-primary)]">Collapse sidebar by default</div>
										<div class="text-xs text-[var(--text-muted)]">Start desktop sessions with the compact icon sidebar.</div>
									</div>
									<input
										type="checkbox"
										bind:checked={form.theme.sidebar_default_collapsed}
										class="h-4 w-4 shrink-0"
									/>
								</label>
								<label class="flex cursor-pointer items-center justify-between gap-4">
									<div>
										<div class="text-sm font-medium text-[var(--text-primary)]">Allow user theme override</div>
										<div class="text-xs text-[var(--text-muted)]">Let users switch light/dark mode from the top bar.</div>
									</div>
									<input
										type="checkbox"
										bind:checked={form.theme.allow_user_theme_override}
										class="h-4 w-4 shrink-0"
									/>
								</label>
							</div>
						</div>
					</Card>

					<!-- Live Preview Card -->
					<Card padding="lg">
						{#snippet header()}
							<h2 class="text-sm font-semibold text-[var(--text-primary)]">Live Preview</h2>
						{/snippet}
						<div class="flex flex-col gap-3">
							<div class="rounded-lg border border-[var(--border)] bg-[var(--brand-subtle)] p-3.5">
								<Badge variant="brand">Brand Accent</Badge>
								<p class="mt-2 text-sm font-semibold text-[var(--text-primary)]">
									{form.site.site_name || 'GoHeadless'}
								</p>
								<p class="text-xs text-[var(--text-secondary)]">
									{form.site.tagline || 'Admin Console'}
								</p>
							</div>
							<div class="flex flex-wrap gap-2">
								<Button variant="primary" size="sm">Primary</Button>
								<Button variant="outline" size="sm">Outline</Button>
							</div>
							<p class="font-mono text-xs text-[var(--text-muted)]">
								{form.theme.primary_color} · radius-{form.theme.border_radius}
							</p>
						</div>
					</Card>
				</div>
			{:else if activeTab === 'api'}
				<div in:fade={{ duration: 150 }}>
					<Card padding="lg">
						{#snippet header()}
							<h2 class="text-sm font-semibold text-[var(--text-primary)]">API & System Behavior</h2>
							<p class="mt-0.5 text-xs text-[var(--text-muted)]">
								Default pagination limits, API documentation visibility, and maintenance controls.
							</p>
						{/snippet}

						<div class="flex flex-col gap-5">
							<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
								<Input
									id="default-page-size"
									label="Default Page Size"
									type="number"
									min="1"
									max="200"
									bind:value={form.api.default_page_size}
									description="Number of records returned when no limit is specified."
								/>
								<Input
									id="max-page-size"
									label="Max Page Size"
									type="number"
									min="1"
									max="500"
									bind:value={form.api.max_page_size}
									description="Upper cap on the limit query parameter."
								/>
							</div>

							<div class="flex flex-col gap-4 border-t border-[var(--border)] pt-4">
								<label class="flex cursor-pointer items-center justify-between gap-4">
									<div>
										<div class="text-sm font-medium text-[var(--text-primary)]">Enable API Docs</div>
										<div class="text-xs text-[var(--text-muted)]">Show interactive OpenAPI documentation links in the panel.</div>
									</div>
									<input type="checkbox" bind:checked={form.api.enable_api_docs} class="h-4 w-4 shrink-0" />
								</label>

								<label class="flex cursor-pointer items-center justify-between gap-4">
									<div>
										<div class="text-sm font-medium text-[var(--text-primary)]">Maintenance Mode</div>
										<div class="text-xs text-[var(--text-muted)]">Flag the system as undergoing maintenance.</div>
									</div>
									<input type="checkbox" bind:checked={form.api.maintenance_mode} class="h-4 w-4 shrink-0" />
								</label>

								{#if form.api.maintenance_mode}
									<div class="flex flex-col gap-1.5">
										<label for="maint-msg" class="text-xs font-medium text-[var(--text-secondary)]">
											Maintenance Message
										</label>
										<textarea
											id="maint-msg"
											rows="3"
											bind:value={form.api.maintenance_message}
											class="w-full"
										></textarea>
									</div>
								{/if}
							</div>
						</div>
					</Card>
				</div>
			{:else if activeTab === 'media'}
				<div in:fade={{ duration: 150 }}>
					<Card padding="lg">
						{#snippet header()}
							<h2 class="text-sm font-semibold text-[var(--text-primary)]">Media & Upload Limits</h2>
							<p class="mt-0.5 text-xs text-[var(--text-muted)]">
								Configure file upload size limits and allowed file extensions.
							</p>
						{/snippet}

						<div class="flex flex-col gap-5">
							<div class="max-w-xs">
								<Input
									id="max-upload-mb"
									label="Max Upload Size (MB)"
									type="number"
									min="1"
									max="500"
									bind:value={form.media.max_upload_mb}
								/>
							</div>

							<div class="flex flex-col gap-1.5">
								<span class="text-xs font-medium text-[var(--text-secondary)]">Allowed File Extensions</span>
								<TagInput
									bind:value={form.media.allowed_extensions}
									placeholder="e.g. png, jpg, webp, pdf (press Enter)"
									unique={true}
								/>
								<p class="text-xs text-[var(--text-muted)]">
									Enter lowercase extensions without a leading dot.
								</p>
							</div>
						</div>
					</Card>
				</div>
			{:else if activeTab === 'security'}
				<div in:fade={{ duration: 150 }}>
					<Card padding="lg">
						{#snippet header()}
							<h2 class="text-sm font-semibold text-[var(--text-primary)]">Security & Authentication</h2>
							<p class="mt-0.5 text-xs text-[var(--text-muted)]">
								Manage session duration, password requirements, and registration policy.
							</p>
						{/snippet}

						<div class="flex flex-col gap-5">
							<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
								<Input
									id="session-timeout"
									label="Session Timeout (hours)"
									type="number"
									min="1"
									max="720"
									bind:value={form.security.session_timeout_hours}
								/>
								<Input
									id="min-password-len"
									label="Minimum Password Length"
									type="number"
									min="6"
									max="128"
									bind:value={form.security.min_password_length}
								/>
							</div>

							<div class="border-t border-[var(--border)] pt-4">
								<label class="flex cursor-pointer items-center justify-between gap-4">
									<div>
										<div class="text-sm font-medium text-[var(--text-primary)]">Allow Public Registration</div>
										<div class="text-xs text-[var(--text-muted)]">Allow non-admin visitors to create accounts if enabled.</div>
									</div>
									<input
										type="checkbox"
										bind:checked={form.security.allow_public_registration}
										class="h-4 w-4 shrink-0"
									/>
								</label>
							</div>
						</div>
					</Card>
				</div>
			{/if}
		</div>

		{#if form.updated_at}
			<p class="text-right text-xs text-[var(--text-muted)]">
				Last updated {new Date(form.updated_at).toLocaleString()}
			</p>
		{/if}
	{/if}
</div>

<ConfirmDialog
	open={resetDialogOpen}
	title="Reset configuration?"
	message="This will restore all system settings to their default values."
	confirmLabel="Reset Defaults"
	loading={resetting}
	onconfirm={handleReset}
	oncancel={() => (resetDialogOpen = false)}
/>
