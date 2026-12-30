<script lang="ts">
	import { onMount } from 'svelte';
	import { auth } from '$lib/stores/auth';
	import { adminApi } from '$lib/api/admin';
	import { toast } from '$lib/stores/toast';
	import { Badge, Button, Card, Icon, PageHeader, type IconName } from '$lib/shared';

	let stats = $state<Record<string, number>>({});
	let loading = $state(true);

	onMount(async () => {
		if ($auth.user?.is_initial_admin) {
			try {
				stats = await adminApi.getStats();
			} catch {
				toast.error('Failed to load dashboard statistics');
			} finally {
				loading = false;
			}
		} else {
			loading = false;
		}
	});

	const statCards = $derived<{ label: string; value: number; icon: IconName; href: string }[]>([
		{ label: 'Collections', value: stats.collections || 0, icon: 'collections', href: '/collections' },
		{ label: 'Records', value: stats.records || 0, icon: 'file', href: '/collections' },
		{ label: 'Users', value: stats.users || 0, icon: 'users', href: '/admin/users' },
		{ label: 'Roles', value: stats.roles || 0, icon: 'shield', href: '/admin/roles' }
	]);

	const quickActions: { title: string; desc: string; href: string; icon: IconName; external?: boolean }[] = [
		{ title: 'Manage Collections', desc: 'Define schemas & access rules', href: '/collections', icon: 'collections' },
		{ title: 'Manage Users', desc: 'Accounts & role assignments', href: '/admin/users', icon: 'users' },
		{ title: 'API Explorer', desc: 'Interactive OpenAPI docs', href: '/docs/', icon: 'code', external: true },
		{ title: 'Design System', desc: 'UI tokens & components', href: '/design-system', icon: 'palette' }
	];
</script>

<div class="flex flex-col gap-6">
	<PageHeader
		title="Welcome back, {$auth.user?.username ?? 'Admin'}"
		description="Manage your content schemas, records, and API access from one place."
	>
		{#snippet actions()}
			<Button href="/collections/new" variant="primary">
				<Icon name="plus" size={16} />
				New Collection
			</Button>
		{/snippet}
	</PageHeader>

	{#if $auth.user?.is_initial_admin}
		<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
			{#each statCards as stat}
				<a href={stat.href} class="group block">
					<Card interactive padding="md">
						<div class="flex items-start justify-between">
							<div class="flex flex-col gap-1">
								<span class="text-xs font-medium text-[var(--text-muted)]">{stat.label}</span>
								{#if loading}
									<div class="mt-1 h-7 w-14 animate-pulse rounded-md bg-[var(--surface-alt)]"></div>
								{:else}
									<span class="text-2xl font-semibold tracking-tight text-[var(--text-primary)]">
										{stat.value}
									</span>
								{/if}
							</div>
							<div
								class="flex h-9 w-9 items-center justify-center rounded-lg border border-[var(--border)] bg-[var(--surface-alt)] text-[var(--text-secondary)] transition-colors group-hover:border-[var(--brand)]/30 group-hover:bg-[var(--brand-light)] group-hover:text-[var(--brand)]"
							>
								<Icon name={stat.icon} size={18} />
							</div>
						</div>
					</Card>
				</a>
			{/each}
		</div>
	{/if}

	<div class="grid grid-cols-1 gap-6 lg:grid-cols-3">
		<div class="flex flex-col gap-6 lg:col-span-2">
			<!-- Hero CTA -->
			<div class="relative overflow-hidden rounded-xl border border-[var(--brand)]/20 bg-[var(--surface)] p-6 shadow-xs">
				<div class="relative z-10 flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
					<div class="max-w-lg">
						<Badge variant="brand" class="mb-2.5">Schema-Driven API</Badge>
						<h2 class="text-lg font-semibold text-[var(--text-primary)]">Build your next content API</h2>
						<p class="mt-1 text-sm text-[var(--text-secondary)]">
							Create collections with dynamic fields and RBAC policies. GoHeadless automatically generates REST endpoints and OpenAPI documentation.
						</p>
					</div>
					<div class="flex shrink-0 items-center gap-2">
						<Button href="/collections/new" variant="primary">
							Create Collection
							<Icon name="arrow-right" size={15} />
						</Button>
					</div>
				</div>
				<div class="pointer-events-none absolute -right-12 -top-12 h-48 w-48 rounded-full bg-[var(--brand)]/10 blur-3xl"></div>
			</div>

			<!-- Quick Actions -->
			<Card padding="md">
				{#snippet header()}
					<h3 class="text-sm font-semibold text-[var(--text-primary)]">Quick Actions</h3>
				{/snippet}
				<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
					{#each quickActions as action}
						<a
							href={action.href}
							target={action.external ? '_blank' : undefined}
							rel={action.external ? 'noopener' : undefined}
							class="group flex items-center gap-3 rounded-lg border border-[var(--border)] bg-[var(--surface)] p-3.5 transition-all hover:border-[var(--border-strong)] hover:bg-[var(--surface-alt)]"
						>
							<div
								class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg bg-[var(--surface-alt)] text-[var(--text-secondary)] transition-colors group-hover:bg-[var(--brand-light)] group-hover:text-[var(--brand)]"
							>
								<Icon name={action.icon} size={17} />
							</div>
							<div class="min-w-0 flex-1">
								<div class="flex items-center gap-1.5 text-sm font-medium text-[var(--text-primary)]">
									<span class="truncate">{action.title}</span>
									{#if action.external}
										<Icon name="external" size={12} class="text-[var(--text-muted)]" />
									{/if}
								</div>
								<p class="truncate text-xs text-[var(--text-muted)]">{action.desc}</p>
							</div>
						</a>
					{/each}
				</div>
			</Card>
		</div>

		<!-- Right Column -->
		<div class="flex flex-col gap-6">
			<Card padding="md">
				{#snippet header()}
					<div class="flex items-center justify-between">
						<h3 class="text-sm font-semibold text-[var(--text-primary)]">System Status</h3>
						<Badge variant="success">Healthy</Badge>
					</div>
				{/snippet}
				<dl class="flex flex-col gap-3 text-sm">
					<div class="flex items-center justify-between">
						<dt class="flex items-center gap-2 text-[var(--text-muted)]">
							<Icon name="server" size={14} /> Version
						</dt>
						<dd class="rounded bg-[var(--surface-alt)] px-2 py-0.5 font-mono text-xs text-[var(--text-primary)]">v1.0.0</dd>
					</div>
					<div class="flex items-center justify-between">
						<dt class="flex items-center gap-2 text-[var(--text-muted)]">
							<Icon name="database" size={14} /> Database
						</dt>
						<dd class="font-medium text-[var(--success)]">Connected</dd>
					</div>
					<div class="flex items-center justify-between">
						<dt class="flex items-center gap-2 text-[var(--text-muted)]">
							<Icon name="hard-drive" size={14} /> Storage
						</dt>
						<dd class="font-mono text-xs text-[var(--text-secondary)]">./uploads</dd>
					</div>
					<div class="flex items-center justify-between">
						<dt class="flex items-center gap-2 text-[var(--text-muted)]">
							<Icon name="sparkles" size={14} /> Runtime
						</dt>
						<dd class="text-xs font-medium text-[var(--text-secondary)]">Go + Bun SSR</dd>
					</div>
				</dl>
			</Card>

			<Card padding="md" class="border-[var(--brand)]/20 bg-[var(--brand-subtle)]">
				<h3 class="text-sm font-semibold text-[var(--text-primary)]">Resources</h3>
				<p class="mt-1.5 text-xs leading-relaxed text-[var(--text-secondary)]">
					Inspect REST endpoints with the built-in API explorer or browse the source repository on GitHub.
				</p>
				<div class="mt-4 flex flex-col gap-2">
					<Button href="/docs/" target="_blank" rel="noopener" variant="outline" size="sm" class="w-full justify-between">
						<span class="flex items-center gap-2"><Icon name="book" size={14} /> Open API Docs</span>
						<Icon name="external" size={12} />
					</Button>
					<Button
						href="https://github.com/Skyleaft/GoHeadless"
						target="_blank"
						rel="noopener"
						variant="ghost"
						size="sm"
						class="w-full justify-between"
					>
						<span class="flex items-center gap-2"><Icon name="github" size={14} /> GitHub Repository</span>
						<Icon name="external" size={12} />
					</Button>
				</div>
			</Card>
		</div>
	</div>
</div>
