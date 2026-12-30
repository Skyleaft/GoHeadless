<script lang="ts">
	import { flip } from 'svelte/animate';
	import { fade, fly } from 'svelte/transition';
	import { toast } from '$lib/stores/toast';
	import Icon, { type IconName } from './Icon.svelte';
	import { MOTION } from './motion';

	const icons: Record<string, IconName> = {
		success: 'check',
		error: 'x',
		warning: 'alert',
		info: 'info'
	};

	const accentStyles: Record<string, string> = {
		success: 'text-[var(--success)] bg-[var(--success-bg)]',
		error: 'text-[var(--danger)] bg-[var(--danger-bg)]',
		warning: 'text-[var(--warning)] bg-[var(--warning-bg)]',
		info: 'text-[var(--info)] bg-[var(--info-bg)]'
	};

	let toasts = $derived([...$toast]);
</script>

<div class="toast-container">
	{#each toasts as t (t.id)}
		<div
			animate:flip={{ duration: MOTION.base, easing: MOTION.easeOut }}
			in:fly={{ x: 24, duration: MOTION.base, easing: MOTION.easeOut }}
			out:fade={{ duration: MOTION.fast }}
			class="pointer-events-auto flex w-80 max-w-[calc(100vw-2.5rem)] items-start gap-3 rounded-xl border border-[var(--border)] bg-[var(--surface)] p-3.5 shadow-lg"
			role="alert"
		>
			<div
				class="flex h-6 w-6 shrink-0 items-center justify-center rounded-md {accentStyles[t.type]}"
			>
				<Icon name={icons[t.type]} size={14} strokeWidth={2.25} />
			</div>
			<p class="flex-1 pt-0.5 text-sm font-medium text-[var(--text-primary)]">{t.message}</p>
			<button
				type="button"
				onclick={() => toast.remove(t.id)}
				class="shrink-0 rounded-md p-1 text-[var(--text-muted)] transition-colors hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)]"
				aria-label="Dismiss"
			>
				<Icon name="x" size={14} />
			</button>
		</div>
	{/each}
</div>
