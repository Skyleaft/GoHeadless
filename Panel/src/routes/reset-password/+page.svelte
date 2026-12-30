<script lang="ts">
	import { page } from '$app/state';
	import { resetPassword } from '$lib/api/auth';
	import { systemSettings } from '$lib/stores/settings';
	import { toast } from '$lib/stores/toast';
	import { Button, Icon, Input } from '$lib/shared';

	let token = $derived(page.url.searchParams.get('token') ?? '');
	let newPassword = $state('');
	let confirmPassword = $state('');
	let loading = $state(false);
	let done = $state(false);

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		if (!token) {
			toast.error('Reset token is missing');
			return;
		}
		if (newPassword.length < 6) {
			toast.error('Password must be at least 6 characters');
			return;
		}
		if (newPassword !== confirmPassword) {
			toast.error('Passwords do not match');
			return;
		}
		loading = true;
		try {
			await resetPassword(token, newPassword);
			done = true;
			toast.success('Password updated successfully');
		} catch (err: any) {
			toast.error(err.message || 'Failed to reset password');
		} finally {
			loading = false;
		}
	}
</script>

<svelte:head>
	<title>Reset Password | {$systemSettings.site.site_name || 'GoHeadless'}</title>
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
					Reset your password
				</h1>
				<p class="mt-1 text-sm text-[var(--text-muted)]">
					Choose a new password for your account.
				</p>
			</div>

			{#if done}
				<div class="flex flex-col gap-4 px-6 pb-8 text-center">
					<div class="rounded-xl border border-[var(--brand)]/25 bg-[var(--brand-subtle)] p-4 text-sm text-[var(--text-secondary)]">
						Your password has been updated. You can now sign in with your new password.
					</div>
					<Button href="/login" variant="primary" size="lg" class="w-full">
						Sign In
						<Icon name="arrow-right" size={16} />
					</Button>
				</div>
			{:else if !token}
				<div class="flex flex-col gap-4 px-6 pb-8 text-center">
					<div class="rounded-xl border border-[var(--danger)]/30 bg-[var(--danger-bg)] p-4 text-sm text-[var(--danger)]">
						This reset link is missing a valid token. Please request a new reset link.
					</div>
					<Button href="/forgot-password" variant="outline" size="lg" class="w-full">
						Request New Link
					</Button>
				</div>
			{:else}
				<form onsubmit={handleSubmit} class="flex flex-col gap-4 px-6 pb-8">
					<Input
						id="new-password"
						label="New Password"
						type="password"
						placeholder="••••••••"
						autocomplete="new-password"
						description="Minimum 6 characters"
						required
						bind:value={newPassword}
						disabled={loading}
					/>
					<Input
						id="confirm-password"
						label="Confirm Password"
						type="password"
						placeholder="••••••••"
						autocomplete="new-password"
						required
						bind:value={confirmPassword}
						disabled={loading}
					/>

					<Button type="submit" variant="primary" size="lg" class="mt-1 w-full" {loading}>
						{#if loading}
							Updating…
						{:else}
							Update Password
							<Icon name="check" size={16} />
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
