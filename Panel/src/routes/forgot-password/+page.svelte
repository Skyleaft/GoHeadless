<script lang="ts">
	import { forgotPassword } from '$lib/api/auth';
	import { systemSettings } from '$lib/stores/settings';
	import { toast } from '$lib/stores/toast';
	import { Button, Icon, Input } from '$lib/shared';

	let identifier = $state('');
	let loading = $state(false);
	let submitted = $state(false);

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!identifier.trim()) {
			toast.error('Please enter your username or email');
			return;
		}
		loading = true;
		try {
			await forgotPassword(identifier.trim());
			submitted = true;
			toast.success('Reset request received');
		} catch (err: any) {
			toast.error(err.message || 'Failed to submit request');
		} finally {
			loading = false;
		}
	}
</script>

<svelte:head>
	<title>Forgot Password | {$systemSettings.site.site_name || 'GoHeadless'}</title>
</svelte:head>

<div class="auth-bg flex min-h-screen items-center justify-center p-4">
	<div class="w-full max-w-sm">
		<div class="card overflow-hidden shadow-lg animate-scale-in">
			<div class="px-6 pt-8 pb-6 text-center">
				<div
					class="mx-auto mb-4 flex h-11 w-11 items-center justify-center rounded-xl bg-[var(--brand)] text-sm font-bold text-white shadow-sm"
				>
					<Icon name="lock" size={20} />
				</div>
				<h1 class="text-xl font-semibold tracking-tight text-[var(--text-primary)]">
					Forgot your password?
				</h1>
				<p class="mt-1 text-sm text-[var(--text-muted)]">
					Enter your username or email to request a password reset link.
				</p>
			</div>

			{#if submitted}
				<div class="flex flex-col gap-4 px-6 pb-8 text-center">
					<div class="rounded-xl border border-[var(--brand)]/25 bg-[var(--brand-subtle)] p-4 text-sm text-[var(--text-secondary)]">
						If an account matches <strong>{identifier}</strong>, a one-time reset link has been generated.
						Check your email or contact your administrator for the link.
					</div>
					<Button href="/login" variant="primary" size="lg" class="w-full">
						Back to Sign In
					</Button>
				</div>
			{:else}
				<form onsubmit={handleSubmit} class="flex flex-col gap-4 px-6 pb-8">
					<Input
						id="identifier"
						label="Username or Email"
						placeholder="admin or user@example.com"
						autocomplete="username"
						required
						bind:value={identifier}
						disabled={loading}
					/>

					<Button type="submit" variant="primary" size="lg" class="mt-1 w-full" {loading}>
						{#if loading}
							Sending…
						{:else}
							Request Reset Link
							<Icon name="arrow-right" size={16} />
						{/if}
					</Button>

					<div class="pt-1 text-center">
						<a
							href="/login"
							class="text-xs font-medium text-[var(--text-muted)] transition-colors hover:text-[var(--text-primary)]"
						>
							← Back to Sign In
						</a>
					</div>
				</form>
			{/if}
		</div>
	</div>
</div>
