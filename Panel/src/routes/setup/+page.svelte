<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { getSetupStatus, initializeSystem, login } from '$lib/api/auth';
	import { auth } from '$lib/stores/auth';
	import { toast } from '$lib/stores/toast';
	import { Button, Icon, Input, Spinner } from '$lib/shared';

	let username = $state('');
	let password = $state('');
	let confirmPassword = $state('');
	let loading = $state(false);
	let checking = $state(true);

	onMount(async () => {
		try {
			const status = await getSetupStatus();
			if (!status.setup_required) {
				goto('/login');
			}
		} catch {
			toast.error('Failed to connect to backend server');
		} finally {
			checking = false;
		}
	});

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (password !== confirmPassword) {
			toast.error('Passwords do not match');
			return;
		}
		if (password.length < 8) {
			toast.error('Password must be at least 8 characters');
			return;
		}

		loading = true;
		try {
			await initializeSystem({ username, password });
			toast.success('System initialized successfully!');
			const res = await login({ username, password });
			auth.login(res.user, res.token);
			goto('/');
		} catch (err: any) {
			toast.error(err.message || 'Failed to initialize system');
		} finally {
			loading = false;
		}
	}
</script>

<svelte:head>
	<title>Initial Setup | GoHeadless CMS</title>
</svelte:head>

<div class="auth-bg flex min-h-screen items-center justify-center p-4">
	<div class="w-full max-w-sm">
		{#if checking}
			<div class="flex flex-col items-center gap-3 text-center">
				<Spinner size="lg" />
				<p class="text-sm text-[var(--text-muted)]">Checking system status…</p>
			</div>
		{:else}
			<div class="card overflow-hidden shadow-lg animate-scale-in">
				<div class="px-6 pt-8 pb-6 text-center">
					<div
						class="mx-auto mb-4 flex h-11 w-11 items-center justify-center rounded-xl bg-[var(--brand)] text-sm font-bold text-white shadow-sm"
					>
						GH
					</div>
					<h1 class="text-xl font-semibold tracking-tight text-[var(--text-primary)]">
						Set up GoHeadless
					</h1>
					<p class="mt-1 text-sm text-[var(--text-muted)]">
						Create your initial superadmin account to get started.
					</p>
				</div>

				<form onsubmit={handleSubmit} class="flex flex-col gap-4 px-6 pb-8">
					<Input
						id="setup-username"
						label="Superadmin Username"
						placeholder="admin"
						autocomplete="username"
						required
						bind:value={username}
						disabled={loading}
					/>

					<Input
						id="setup-password"
						label="Password"
						type="password"
						placeholder="••••••••"
						autocomplete="new-password"
						description="Minimum 8 characters"
						required
						bind:value={password}
						disabled={loading}
					/>

					<Input
						id="setup-confirm"
						label="Confirm Password"
						type="password"
						placeholder="••••••••"
						autocomplete="new-password"
						required
						bind:value={confirmPassword}
						disabled={loading}
					/>

					<Button type="submit" variant="primary" size="lg" class="mt-2 w-full" {loading}>
						{#if !loading}
							Initialize System
							<Icon name="arrow-right" size={16} />
						{:else}
							Initializing…
						{/if}
					</Button>
				</form>
			</div>

			<p class="mt-6 text-center text-xs text-[var(--text-muted)]">
				This account has full administrative access to all collections and users.
			</p>
		{/if}
	</div>
</div>
