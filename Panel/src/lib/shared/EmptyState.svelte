<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon, { type IconName } from './Icon.svelte';

	interface Props {
		title?: string;
		description?: string;
		icon?: IconName;
		children?: Snippet;
	}

	let { title = 'Nothing here yet', description = '', icon = 'inbox', children }: Props = $props();
</script>

<div class="flex flex-col items-center justify-center gap-3 rounded-xl border border-dashed border-[var(--border-strong)] bg-[var(--surface)] px-6 py-14 text-center">
	<div
		class="flex h-12 w-12 items-center justify-center rounded-xl border border-[var(--border)] bg-[var(--surface-alt)] text-[var(--text-muted)]"
	>
		<Icon name={icon} size={22} />
	</div>
	<div class="flex flex-col gap-1">
		<h3 class="text-sm font-semibold text-[var(--text-primary)]">{title}</h3>
		{#if description}
			<p class="max-w-sm text-sm text-[var(--text-muted)]">{description}</p>
		{/if}
	</div>
	{#if children}
		<div class="mt-2">{@render children()}</div>
	{/if}
</div>
