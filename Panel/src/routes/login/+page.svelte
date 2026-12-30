<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { getSetupStatus, login } from '$lib/api/auth';
	import { auth } from '$lib/stores/auth';
	import { toast } from '$lib/stores/toast';
	import { Button, Icon, Input, Spinner } from '$lib/shared';

	let username = $state('');
	let password = $state('');
	let loading = $state(false);
	let checking = $state(true);

	onMount(async () => {
		try {
			const status = await getSetupStatus();
			if (status.setup_required) {
				goto('/setup');
			}
		} catch {
			// allow manual login attempt
		} finally {
			checking = false;
		}
	});

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		loading = true;
		try {
			const res = await login({ username, password });
			auth.login(res.user, res.token);
			toast.success(`Welcome back, ${res.user.username}!`);
			goto('/');
		} catch (err: any) {
			toast.error(err.message || 'Login failed. Please check your credentials.');
		} finally {
			loading = false;
		}
	}
</script>

<svelte:head>
	<title>Sign In | GoHeadless CMS</title>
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
						Sign in to GoHeadless
					</h1>
					<p class="mt-1 text-sm text-[var(--text-muted)]">
						Enter your credentials to access the admin console.
					</p>
				</div>

				<form onsubmit={handleSubmit} class="flex flex-col gap-4 px-6 pb-8">
					<Input
						id="username"
						label="Username"
						placeholder="admin"
						autocomplete="username"
						required
						bind:value={username}
						disabled={loading}
					/>

					<Input
						id="password"
						label="Password"
						type="password"
						placeholder="••••••••"
						autocomplete="current-password"
						required
						bind:value={password}
						disabled={loading}
					/>

					<div class="-mt-1 flex justify-end">
						<a
							href="/forgot-password"
							class="text-xs font-medium text-[var(--brand)] transition-colors hover:text-[var(--brand-hover)] hover:underline"
						>
							Forgot password?
						</a>
					</div>

					<Button type="submit" variant="primary" size="lg" class="mt-1 w-full" {loading}>
						{#if !loading}
							Sign In
							<Icon name="arrow-right" size={16} />
						{:else}
							Signing in…
						{/if}
					</Button>
				</form>
			</div>

			<p class="mt-6 text-center text-xs text-[var(--text-muted)]">
				GoHeadless CMS · Schema-driven headless backend
			</p>
		{/if}
	</div>
</div>
