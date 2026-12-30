<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		variant?: 'primary' | 'secondary' | 'outline' | 'ghost' | 'danger';
		size?: 'sm' | 'md' | 'lg';
		loading?: boolean;
		disabled?: boolean;
		type?: 'button' | 'submit' | 'reset';
		href?: string;
		target?: string;
		rel?: string;
		onclick?: (e: MouseEvent) => void;
		class?: string;
		children: Snippet;
	}

	let {
		variant = 'primary',
		size = 'md',
		loading = false,
		disabled = false,
		type = 'button',
		href,
		target,
		rel,
		onclick,
		class: cls = '',
		children
	}: Props = $props();

	const base =
		'inline-flex items-center justify-center gap-2 font-medium rounded-lg transition-all duration-150 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-[var(--brand)] focus-visible:ring-offset-2 focus-visible:ring-offset-[var(--bg)] disabled:pointer-events-none disabled:opacity-50 cursor-pointer select-none whitespace-nowrap';

	const sizes = {
		sm: 'h-8 px-3 text-xs',
		md: 'h-9 px-4 text-sm',
		lg: 'h-11 px-5 text-sm'
	};

	const variants = {
		primary:
			'bg-[var(--brand)] text-white shadow-sm hover:bg-[var(--brand-hover)] active:scale-[0.98]',
		secondary:
			'bg-[var(--surface-alt)] text-[var(--text-primary)] border border-[var(--border)] hover:bg-[var(--surface-hover)] active:scale-[0.98]',
		outline:
			'bg-transparent text-[var(--text-primary)] border border-[var(--border-strong)] hover:bg-[var(--surface-alt)] active:scale-[0.98]',
		ghost:
			'bg-transparent text-[var(--text-secondary)] hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)]',
		danger:
			'bg-[var(--danger)] text-white shadow-sm hover:brightness-110 active:scale-[0.98] focus-visible:ring-[var(--danger)]'
	};
</script>

{#if href}
	<a
		{href}
		{target}
		{rel}
		class="{base} {sizes[size]} {variants[variant]} {cls}"
		{onclick}
	>
		{@render children()}
	</a>
{:else}
	<button
		{type}
		class="{base} {sizes[size]} {variants[variant]} {cls}"
		disabled={disabled || loading}
		{onclick}
	>
		{#if loading}
			<span class="h-3.5 w-3.5 animate-spin rounded-full border-2 border-current border-t-transparent"></span>
		{/if}
		{@render children()}
	</button>
{/if}
