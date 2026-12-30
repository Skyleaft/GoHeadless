<script lang="ts">
	import { onMount } from 'svelte';
	import { collectionsStore } from '$lib/stores/collections';
	import { templatesApi, type PresetSummary, type TemplateImportResult } from '$lib/api/templates';
	import { toast } from '$lib/stores/toast';
	import { Badge, Button, Card, Icon, Input, PageHeader, Select, Spinner } from '$lib/shared';

	let collections = $derived($collectionsStore);
	let presets = $state<PresetSummary[]>([]);
	let loading = $state(true);

	// Export state
	let selectedSlugs = $state<string[]>([]);
	let exportName = $state('');
	let exportGroup = $state('');
	let exportIncludeRecords = $state(true);
	let exportIncludeRoles = $state(true);
	let exportIncludeUsers = $state(true);
	let exporting = $state(false);

	// Import state
	let importFile = $state<File | null>(null);
	let importMode = $state<'skip' | 'overwrite'>('skip');
	let importGroupOverride = $state('');
	let importIncludeRecords = $state(true);
	let importIncludeRoles = $state(true);
	let importIncludeUsers = $state(true);
	let importing = $state(false);
	let fileInput: HTMLInputElement | undefined = $state();

	// Preset install state
	let installingPreset = $state<string | null>(null);
	let downloadingPreset = $state<string | null>(null);
	let downloadingPresetContext = $state<string | null>(null);
	let exportingContext = $state(false);
	let copyingContext = $state(false);
	let downloadingGuide = $state(false);
	let copyingGuide = $state(false);

	// Result summary
	let lastResult = $state<TemplateImportResult | null>(null);

	onMount(async () => {
		try {
			const [, p] = await Promise.all([collectionsStore.load(true), templatesApi.listPresets()]);
			presets = p;
			selectedSlugs = $collectionsStore.map((c) => c.slug);
		} catch (err: any) {
			toast.error(err.message || 'Failed to load templates');
		} finally {
			loading = false;
		}
	});

	function toggleSlug(slug: string) {
		if (selectedSlugs.includes(slug)) {
			selectedSlugs = selectedSlugs.filter((s) => s !== slug);
		} else {
			selectedSlugs = [...selectedSlugs, slug];
		}
	}

	function selectAll() {
		selectedSlugs = collections.map((c) => c.slug);
	}

	function clearSelection() {
		selectedSlugs = [];
	}

	async function handleExport() {
		if (selectedSlugs.length === 0) {
			toast.error('Select at least one collection to export');
			return;
		}
		exporting = true;
		try {
			await templatesApi.exportZip({
				slugs: selectedSlugs,
				include_records: exportIncludeRecords,
				include_roles: exportIncludeRoles,
				include_users: exportIncludeUsers,
				name: exportName,
				group: exportGroup
			});
			toast.success('Template ZIP downloaded');
		} catch (err: any) {
			toast.error(err.message || 'Failed to export template');
		} finally {
			exporting = false;
		}
	}

	function onFileChange(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		importFile = input.files?.[0] ?? null;
	}

	async function handleImport() {
		if (!importFile) {
			toast.error('Please choose a .zip template file');
			return;
		}
		importing = true;
		lastResult = null;
		try {
			const res = await templatesApi.importZip(importFile, {
				mode: importMode,
				group_override: importGroupOverride,
				include_records: importIncludeRecords,
				include_roles: importIncludeRoles,
				include_users: importIncludeUsers
			});
			lastResult = res;
			await collectionsStore.load(true);
			toast.success(
				`Imported ${res.created.length + res.updated.length} collection(s) and ${res.records_imported} record(s)`
			);
			importFile = null;
			if (fileInput) fileInput.value = '';
		} catch (err: any) {
			toast.error(err.message || 'Failed to import template');
		} finally {
			importing = false;
		}
	}

	async function handleInstallPreset(preset: PresetSummary) {
		installingPreset = preset.id;
		lastResult = null;
		try {
			const res = await templatesApi.installPreset(preset.id, {
				mode: 'skip',
				include_records: true,
				include_roles: true,
				include_users: true
			});
			lastResult = res;
			await collectionsStore.load(true);
			selectedSlugs = $collectionsStore.map((c) => c.slug);
			toast.success(`Installed "${preset.name}" (${res.records_imported} sample records)`);
		} catch (err: any) {
			toast.error(err.message || 'Failed to install preset');
		} finally {
			installingPreset = null;
		}
	}

	async function handleDownloadPreset(preset: PresetSummary) {
		downloadingPreset = preset.id;
		try {
			await templatesApi.downloadPreset(preset.id);
			toast.success(`Downloaded ${preset.id}.zip`);
		} catch (err: any) {
			toast.error(err.message || 'Failed to download preset');
		} finally {
			downloadingPreset = null;
		}
	}

	async function handleDownloadPresetAIContext(preset: PresetSummary) {
		downloadingPresetContext = preset.id;
		try {
			await templatesApi.downloadPresetAIContext(preset.id);
			toast.success(`Downloaded ${preset.id}-ai-context.md`);
		} catch (err: any) {
			toast.error(err.message || 'Failed to download AI context');
		} finally {
			downloadingPresetContext = null;
		}
	}

	async function handleExportAIContext() {
		if (selectedSlugs.length === 0) {
			toast.error('Select at least one collection');
			return;
		}
		exportingContext = true;
		try {
			await templatesApi.downloadAIContext({
				slugs: selectedSlugs,
				include_records: exportIncludeRecords,
				include_roles: exportIncludeRoles,
				include_users: exportIncludeUsers,
				name: exportName,
				group: exportGroup
			});
			toast.success('AI context Markdown downloaded');
		} catch (err: any) {
			toast.error(err.message || 'Failed to download AI context');
		} finally {
			exportingContext = false;
		}
	}

	async function handleCopyAIContext() {
		if (selectedSlugs.length === 0) {
			toast.error('Select at least one collection');
			return;
		}
		copyingContext = true;
		try {
			const md = await templatesApi.fetchAIContextText({
				slugs: selectedSlugs,
				include_records: exportIncludeRecords,
				include_roles: exportIncludeRoles,
				include_users: exportIncludeUsers,
				name: exportName,
				group: exportGroup
			});
			await navigator.clipboard.writeText(md);
			toast.success('AI context copied to clipboard');
		} catch (err: any) {
			toast.error(err.message || 'Failed to copy AI context');
		} finally {
			copyingContext = false;
		}
	}

	async function handleDownloadAIGuide() {
		downloadingGuide = true;
		try {
			await templatesApi.downloadAIGuide();
			toast.success('AI generator guide downloaded');
		} catch (err: any) {
			toast.error(err.message || 'Failed to download guide');
		} finally {
			downloadingGuide = false;
		}
	}

	async function handleCopyAIGuide() {
		copyingGuide = true;
		try {
			const md = await templatesApi.fetchAIGuideText();
			await navigator.clipboard.writeText(md);
			toast.success('AI generator guide copied to clipboard');
		} catch (err: any) {
			toast.error(err.message || 'Failed to copy guide');
		} finally {
			copyingGuide = false;
		}
	}

	const modeOptions = [
		{ value: 'skip', label: 'Skip existing collections' },
		{ value: 'overwrite', label: 'Overwrite existing schemas' }
	];
</script>

<svelte:head>
	<title>Collection Templates | GoHeadless</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<PageHeader
		title="Collection Templates"
		description="Import and export collections with schemas and sample records as portable ZIP packages."
	/>

	{#if loading}
		<div class="card flex flex-col items-center justify-center gap-3 py-20">
			<Spinner size="lg" />
			<p class="text-sm text-[var(--text-muted)]">Loading templates…</p>
		</div>
	{:else}
		<!-- Import Result Banner -->
		{#if lastResult}
			<Card padding="md" class="border-[var(--brand)]/30 bg-[var(--brand-subtle)]">
				<div class="flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between">
					<div class="flex flex-col gap-1.5">
						<div class="flex flex-wrap items-center gap-2">
							<Icon name="check" size={16} class="text-[var(--brand)]" />
							<span class="text-sm font-semibold text-[var(--text-primary)]">
								{lastResult.template_name}
							</span>
							{#if lastResult.group}
								<Badge variant="brand">{lastResult.group}</Badge>
							{/if}
						</div>
						<div class="flex flex-wrap gap-2 text-xs text-[var(--text-secondary)]">
							<span>Created: <strong>{lastResult.created.length}</strong></span>
							<span>·</span>
							<span>Updated: <strong>{lastResult.updated.length}</strong></span>
							<span>·</span>
							<span>Skipped: <strong>{lastResult.skipped.length}</strong></span>
							<span>·</span>
							<span>Records: <strong>{lastResult.records_imported}</strong></span>
							<span>·</span>
							<span>Roles: <strong>{(lastResult.roles_created?.length ?? 0) + (lastResult.roles_updated?.length ?? 0)}</strong></span>
							<span>·</span>
							<span>Users: <strong>{lastResult.users_created?.length ?? 0}</strong></span>
						</div>
						{#if lastResult.errors && lastResult.errors.length > 0}
							<ul class="mt-1 list-disc pl-5 text-xs text-[var(--danger)]">
								{#each lastResult.errors as err}
									<li>{err}</li>
								{/each}
							</ul>
						{/if}
					</div>
					<Button variant="ghost" size="sm" onclick={() => (lastResult = null)}>
						<Icon name="x" size={14} />
					</Button>
				</div>
			</Card>
		{/if}

		<!-- Starter Templates -->
		<section class="flex flex-col gap-3">
			<h2 class="text-sm font-semibold text-[var(--text-primary)]">Starter Templates</h2>
			<div class="grid grid-cols-1 gap-4 md:grid-cols-2">
				{#each presets as preset (preset.id)}
					<Card padding="md">
						<div class="flex h-full flex-col gap-3">
							<div class="flex items-start justify-between gap-2">
								<div class="min-w-0">
									<div class="flex flex-wrap items-center gap-2">
										<h3 class="text-sm font-semibold text-[var(--text-primary)]">{preset.name}</h3>
										<Badge variant="brand">{preset.group}</Badge>
									</div>
									<p class="mt-1 text-xs text-[var(--text-secondary)]">{preset.description}</p>
								</div>
							</div>

							<div class="flex flex-wrap gap-1.5">
								{#each preset.collections as colSlug}
									<code class="rounded border border-[var(--border)] bg-[var(--surface-alt)] px-2 py-0.5 font-mono text-[11px] text-[var(--text-secondary)]">
										/{colSlug}
									</code>
								{/each}
								<Badge variant="default">{preset.record_count} sample records</Badge>
								{#if preset.role_count > 0}
									<Badge variant="default">{preset.role_count} role{preset.role_count !== 1 ? 's' : ''}</Badge>
								{/if}
								{#if preset.user_count > 0}
									<Badge variant="default">{preset.user_count} user{preset.user_count !== 1 ? 's' : ''}</Badge>
								{/if}
							</div>

							<div class="mt-auto flex flex-wrap items-center gap-2 pt-2">
								<Button
									variant="primary"
									size="sm"
									loading={installingPreset === preset.id}
									disabled={installingPreset !== null}
									onclick={() => handleInstallPreset(preset)}
								>
									<Icon name="plus" size={14} />
									Install Template
								</Button>
								<Button
									variant="outline"
									size="sm"
									loading={downloadingPreset === preset.id}
									onclick={() => handleDownloadPreset(preset)}
								>
									<Icon name="layers" size={14} />
									Download ZIP
								</Button>
								<Button
									variant="ghost"
									size="sm"
									loading={downloadingPresetContext === preset.id}
									onclick={() => handleDownloadPresetAIContext(preset)}
								>
									<Icon name="sparkles" size={14} />
									AI Context (.md)
								</Button>
							</div>
						</div>
					</Card>
				{/each}
			</div>
		</section>

		<!-- Import & Export Grid -->
		<div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
			<!-- Import Template -->
			<Card padding="lg">
				{#snippet header()}
					<h2 class="text-sm font-semibold text-[var(--text-primary)]">Import Template (.zip)</h2>
					<p class="mt-0.5 text-xs text-[var(--text-muted)]">
						Upload a ZIP template containing collection schemas and optional sample records.
					</p>
				{/snippet}

				<div class="flex flex-col gap-4">
					<button
						type="button"
						onclick={() => fileInput?.click()}
						class="flex w-full cursor-pointer flex-col items-center justify-center gap-2 rounded-xl border-2 border-dashed border-[var(--border-strong)] bg-[var(--surface-alt)]/60 px-4 py-7 text-center transition-colors hover:border-[var(--brand)] hover:bg-[var(--brand-subtle)]"
					>
						<Icon name="inbox" size={22} class="text-[var(--text-muted)]" />
						{#if importFile}
							<span class="text-sm font-medium text-[var(--text-primary)]">{importFile.name}</span>
							<span class="text-xs text-[var(--text-muted)]">
								{(importFile.size / 1024).toFixed(1)} KB — click to change
							</span>
						{:else}
							<span class="text-sm font-medium text-[var(--text-primary)]">Choose a template ZIP file</span>
							<span class="text-xs text-[var(--text-muted)]">Supports manifest.json, collections/*.json, records/*.json</span>
						{/if}
					</button>
					<input
						bind:this={fileInput}
						type="file"
						accept=".zip,application/zip"
						class="sr-only"
						onchange={onFileChange}
					/>

					<Select
						id="import-mode"
						label="If collection slug exists"
						options={modeOptions}
						bind:value={importMode}
					/>

					<Input
						id="import-group"
						label="Group Override (optional)"
						placeholder="e.g. Blog, E-Commerce"
						bind:value={importGroupOverride}
						description="Assign all imported collections into this sidebar group."
					/>

					<div class="flex flex-wrap items-center gap-x-5 gap-y-2">
						<label class="flex cursor-pointer items-center gap-2 text-sm text-[var(--text-secondary)]">
							<input type="checkbox" bind:checked={importIncludeRecords} class="h-4 w-4" />
							<span>Records</span>
						</label>
						<label class="flex cursor-pointer items-center gap-2 text-sm text-[var(--text-secondary)]">
							<input type="checkbox" bind:checked={importIncludeRoles} class="h-4 w-4" />
							<span>Roles</span>
						</label>
						<label class="flex cursor-pointer items-center gap-2 text-sm text-[var(--text-secondary)]">
							<input type="checkbox" bind:checked={importIncludeUsers} class="h-4 w-4" />
							<span>Users</span>
						</label>
					</div>

					<div class="flex flex-wrap items-center gap-2">
						<Button
							variant="primary"
							loading={importing}
							disabled={!importFile || importing}
							onclick={handleImport}
						>
							<Icon name="check" size={15} />
							Import Template
						</Button>
						<Button
							variant="outline"
							loading={downloadingGuide}
							onclick={handleDownloadAIGuide}
						>
							<Icon name="sparkles" size={15} />
							AI Generator Guide (.md)
						</Button>
						<Button
							variant="ghost"
							loading={copyingGuide}
							onclick={handleCopyAIGuide}
						>
							<Icon name="code" size={15} />
							Copy Guide
						</Button>
					</div>
				</div>
			</Card>

			<!-- Export Template -->
			<Card padding="lg">
				{#snippet header()}
					<div class="flex flex-wrap items-center justify-between gap-2">
						<div>
							<h2 class="text-sm font-semibold text-[var(--text-primary)]">Export Template (.zip)</h2>
							<p class="mt-0.5 text-xs text-[var(--text-muted)]">
								Pack selected collections into a reusable ZIP template.
							</p>
						</div>
						<div class="flex items-center gap-1">
							<Button variant="ghost" size="sm" onclick={selectAll}>All</Button>
							<Button variant="ghost" size="sm" onclick={clearSelection}>Clear</Button>
						</div>
					</div>
				{/snippet}

				<div class="flex flex-col gap-4">
					<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
						<Input
							id="export-name"
							label="Template Name"
							placeholder="My Article App"
							bind:value={exportName}
						/>
						<Input
							id="export-group"
							label="Group Label"
							placeholder="e.g. Blog"
							bind:value={exportGroup}
						/>
					</div>

					<div class="flex flex-col gap-1.5">
						<span class="text-xs font-medium text-[var(--text-secondary)]">
							Collections ({selectedSlugs.length} / {collections.length})
						</span>
						{#if collections.length === 0}
							<p class="rounded-lg border border-[var(--border)] bg-[var(--surface-alt)] px-3 py-4 text-center text-xs text-[var(--text-muted)]">
								No collections available to export yet.
							</p>
						{:else}
							<div class="flex max-h-52 flex-col divide-y divide-[var(--border)] overflow-y-auto rounded-xl border border-[var(--border)]">
								{#each collections as col (col.slug)}
									<label class="flex cursor-pointer items-center gap-3 px-3 py-2.5 text-sm transition-colors hover:bg-[var(--surface-alt)]">
										<input
											type="checkbox"
											checked={selectedSlugs.includes(col.slug)}
											onchange={() => toggleSlug(col.slug)}
											class="h-4 w-4 shrink-0"
										/>
										<span class="min-w-0 flex-1 truncate font-medium text-[var(--text-primary)]">
											{col.name}
										</span>
										{#if col.group}
											<Badge variant="default">{col.group}</Badge>
										{/if}
										<code class="hidden font-mono text-[11px] text-[var(--text-muted)] sm:inline">
											/{col.slug}
										</code>
									</label>
								{/each}
							</div>
						{/if}
					</div>

					<div class="flex flex-wrap items-center gap-x-5 gap-y-2">
						<label class="flex cursor-pointer items-center gap-2 text-sm text-[var(--text-secondary)]">
							<input type="checkbox" bind:checked={exportIncludeRecords} class="h-4 w-4" />
							<span>Records</span>
						</label>
						<label class="flex cursor-pointer items-center gap-2 text-sm text-[var(--text-secondary)]">
							<input type="checkbox" bind:checked={exportIncludeRoles} class="h-4 w-4" />
							<span>Roles</span>
						</label>
						<label class="flex cursor-pointer items-center gap-2 text-sm text-[var(--text-secondary)]">
							<input type="checkbox" bind:checked={exportIncludeUsers} class="h-4 w-4" />
							<span>Users (no hashes)</span>
						</label>
					</div>

					<div class="flex flex-wrap items-center gap-2">
						<Button
							variant="primary"
							loading={exporting}
							disabled={selectedSlugs.length === 0 || exporting}
							onclick={handleExport}
						>
							<Icon name="layers" size={15} />
							Export ZIP
						</Button>
						<Button
							variant="outline"
							loading={exportingContext}
							disabled={selectedSlugs.length === 0 || exportingContext}
							onclick={handleExportAIContext}
						>
							<Icon name="sparkles" size={15} />
							AI Context (.md)
						</Button>
						<Button
							variant="ghost"
							loading={copyingContext}
							disabled={selectedSlugs.length === 0 || copyingContext}
							onclick={handleCopyAIContext}
						>
							<Icon name="code" size={15} />
							Copy Context
						</Button>
					</div>
				</div>
			</Card>
		</div>
	{/if}
</div>
