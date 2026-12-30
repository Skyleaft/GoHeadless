<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		padding?: 'none' | 'sm' | 'md' | 'lg';
		interactive?: boolean;
		class?: string;
		header?: Snippet;
		footer?: Snippet;
		children: Snippet;
	}

	let {
		padding = 'md',
		interactive = false,
		class: cls = '',
		header,
		footer,
		children
	}: Props = $props();

	const paddings = {
		none: '',
		sm: 'p-4',
		md: 'p-5',
		lg: 'p-6'
	};
</script>

<div
	class="card {interactive
		? 'transition-all duration-150 hover:border-[var(--border-strong)] hover:shadow-md'
		: ''} {cls}"
>
	{#if header}
		<div class="card-header">{@render header()}</div>
	{/if}
	<div class={paddings[padding]}>{@render children()}</div>
	{#if footer}
		<div class="card-footer">{@render footer()}</div>
	{/if}
</div>
