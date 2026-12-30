<script lang="ts">
	import type { Field } from '$lib/types/collection';
	import BaseField from './BaseField.svelte';
	import { Icon } from '$lib/shared';

	interface Props {
		field: Field;
		data: any;
	}

	let { field, data = $bindable() }: Props = $props();

	let touched = $state(false);
	let showPassword = $state(false);

	let inputType = $derived(
		field.type === 'email'
			? 'email'
			: field.type === 'password'
				? showPassword
					? 'text'
					: 'password'
				: field.type === 'url'
					? 'url'
					: field.type === 'phone'
						? 'tel'
						: 'text'
	);

	let defaultPlaceholder = $derived(
		field.placeholder ||
			(field.type === 'email'
				? 'name@example.com'
				: field.type === 'phone'
					? '+62 812 3456 7890'
					: field.type === 'url'
						? 'https://example.com'
						: field.type === 'password'
							? '••••••••'
							: '')
	);

	let strVal = $derived(typeof data === 'string' ? data.trim() : '');

	let validationError = $derived.by(() => {
		if (!strVal) return '';
		if (field.type === 'email') {
			return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(strVal) ? '' : 'Please enter a valid email address';
		}
		if (field.type === 'phone') {
			const digits = strVal.replace(/\D/g, '');
			const allowedChars = /^[+\d\s\-().]+$/.test(strVal);
			if (!allowedChars || digits.length < 7 || digits.length > 15) {
				return 'Enter a valid phone number (7–15 digits)';
			}
			return '';
		}
		if (field.type === 'url') {
			try {
				const u = new URL(strVal);
				return u.protocol === 'http:' || u.protocol === 'https:'
					? ''
					: 'URL must start with http:// or https://';
			} catch {
				return 'Please enter a valid URL';
			}
		}
		return '';
	});

	let showError = $derived(touched && Boolean(validationError));
	let isValidSpecial = $derived(
		Boolean(strVal) && !validationError && ['email', 'phone', 'url'].includes(field.type)
	);

	let hasLeading = $derived(['email', 'phone', 'url', 'password'].includes(field.type));
	let hasTrailing = $derived(
		field.type === 'password' || (isValidSpecial && ['email', 'phone', 'url'].includes(field.type))
	);
</script>

<BaseField {field}>
	{#snippet children({ id })}
		<div class="gap-1 flex flex-col">
			<div class="relative flex items-center">
				{#if field.type === 'email'}
					<span
						class="left-3 pointer-events-none absolute text-[var(--text-muted)]"
						aria-hidden="true"
					>
						<svg
							width="15"
							height="15"
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="1.75"
							stroke-linecap="round"
							stroke-linejoin="round"
						>
							<rect width="20" height="16" x="2" y="4" rx="2" />
							<path d="m22 7-8.97 5.7a1.94 1.94 0 0 1-2.06 0L2 7" />
						</svg>
					</span>
				{:else if field.type === 'phone'}
					<span
						class="left-3 pointer-events-none absolute text-[var(--text-muted)]"
						aria-hidden="true"
					>
						<svg
							width="15"
							height="15"
							viewBox="0 0 24 24"
							fill="none"
							stroke="currentColor"
							stroke-width="1.75"
							stroke-linecap="round"
							stroke-linejoin="round"
						>
							<path
								d="M22 16.92v3a2 2 0 0 1-2.18 2 19.79 19.79 0 0 1-8.63-3.07 19.5 19.5 0 0 1-6-6 19.79 19.79 0 0 1-3.07-8.67A2 2 0 0 1 4.11 2h3a2 2 0 0 1 2 1.72 12.84 12.84 0 0 0 .7 2.81 2 2 0 0 1-.45 2.11L8.09 9.91a16 16 0 0 0 6 6l1.27-1.27a2 2 0 0 1 2.11-.45 12.84 12.84 0 0 0 2.81.7A2 2 0 0 1 22 16.92z"
							/>
						</svg>
					</span>
				{:else if field.type === 'url'}
					<span
						class="left-3 pointer-events-none absolute text-[var(--text-muted)]"
						aria-hidden="true"
					>
						<Icon name="external" size={14} />
					</span>
				{:else if field.type === 'password'}
					<span
						class="left-3 pointer-events-none absolute text-[var(--text-muted)]"
						aria-hidden="true"
					>
						<Icon name="lock" size={14} />
					</span>
				{/if}

				<input
					{id}
					type={inputType}
					bind:value={data}
					onblur={() => (touched = true)}
					placeholder={defaultPlaceholder}
					required={field.required}
					autocomplete={field.type === 'email'
						? 'email'
						: field.type === 'phone'
							? 'tel'
							: field.type === 'url'
								? 'url'
								: undefined}
					inputmode={field.type === 'email'
						? 'email'
						: field.type === 'phone'
							? 'tel'
							: field.type === 'url'
								? 'url'
								: undefined}
					class="text-input {hasLeading ? 'pl-9' : 'pl-3'} {hasTrailing
						? 'pr-9'
						: 'pr-3'} {showError ? 'is-invalid' : isValidSpecial ? 'is-valid' : ''}"
				/>

				{#if field.type === 'password'}
					<button
						type="button"
						onclick={() => (showPassword = !showPassword)}
						aria-label={showPassword ? 'Hide password' : 'Show password'}
						class="right-2.5 rounded p-1 absolute cursor-pointer text-[var(--text-muted)] transition-colors hover:text-[var(--text-primary)]"
					>
						<span class="font-medium text-[11px]">{showPassword ? 'Hide' : 'Show'}</span>
					</button>
				{:else if isValidSpecial && field.type === 'email'}
					<a
						href="mailto:{strVal}"
						title="Open in email client"
						aria-label="Send email to {strVal}"
						class="right-2.5 rounded p-1 absolute text-[var(--brand)] transition-colors hover:bg-[var(--brand-light)]"
					>
						<Icon name="external" size={13} />
					</a>
				{:else if isValidSpecial && field.type === 'phone'}
					<a
						href="tel:{strVal.replace(/\s+/g, '')}"
						title="Call number"
						aria-label="Call {strVal}"
						class="right-2.5 rounded p-1 absolute text-[var(--brand)] transition-colors hover:bg-[var(--brand-light)]"
					>
						<Icon name="external" size={13} />
					</a>
				{:else if isValidSpecial && field.type === 'url'}
					<a
						href={strVal}
						target="_blank"
						rel="noopener"
						title="Open URL"
						aria-label="Open {strVal}"
						class="right-2.5 rounded p-1 absolute text-[var(--brand)] transition-colors hover:bg-[var(--brand-light)]"
					>
						<Icon name="external" size={13} />
					</a>
				{/if}
			</div>

			{#if showError}
				<p class="text-xs font-medium text-[var(--danger)]">{validationError}</p>
			{/if}
		</div>
	{/snippet}
</BaseField>

<style>
	.text-input {
		height: 2.25rem;
		border-radius: var(--radius-md);
		font-size: 0.875rem;
		width: 100%;
		border: 1px solid var(--border);
		background: var(--surface);
		color: var(--text-primary);
		transition:
			border-color 150ms ease,
			box-shadow 150ms ease;
	}

	.text-input:hover {
		border-color: var(--border-strong);
	}

	.text-input:focus {
		outline: none;
		border-color: var(--brand);
		box-shadow: 0 0 0 3px rgba(var(--brand-rgb), 0.16);
	}

	.text-input.is-invalid {
		border-color: var(--danger);
	}

	.text-input.is-invalid:focus {
		box-shadow: 0 0 0 3px rgba(220, 38, 38, 0.16);
	}

	.text-input.is-valid {
		border-color: rgba(5, 150, 105, 0.45);
	}
</style>
