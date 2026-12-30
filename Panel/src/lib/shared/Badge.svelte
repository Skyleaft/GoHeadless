<script lang="ts">
	import type { FieldType } from '$lib/types/collection';
	import type { Snippet } from 'svelte';

	interface Props {
		type?: FieldType | string;
		variant?: 'default' | 'brand' | 'success' | 'warning' | 'danger' | 'info';
		class?: string;
		children?: Snippet;
	}

	let { type, variant, class: cls = '', children }: Props = $props();

	const variantMap: Record<string, string> = {
		default: 'bg-[var(--surface-alt)] text-[var(--text-secondary)] border-[var(--border)]',
		brand: 'bg-[var(--brand-light)] text-[var(--brand)] border-[var(--brand)]/20',
		success: 'bg-[var(--success-bg)] text-[var(--success)] border-[var(--success)]/20',
		warning: 'bg-[var(--warning-bg)] text-[var(--warning)] border-[var(--warning)]/20',
		danger: 'bg-[var(--danger-bg)] text-[var(--danger)] border-[var(--danger)]/20',
		info: 'bg-[var(--info-bg)] text-[var(--info)] border-[var(--info)]/20'
	};

	const fieldTypeMap: Record<string, string> = {
		text: 'bg-sky-50 text-sky-700 border-sky-200/70 dark:bg-sky-500/10 dark:text-sky-300 dark:border-sky-500/20',
		textarea: 'bg-sky-50 text-sky-700 border-sky-200/70 dark:bg-sky-500/10 dark:text-sky-300 dark:border-sky-500/20',
		richtext: 'bg-cyan-50 text-cyan-700 border-cyan-200/70 dark:bg-cyan-500/10 dark:text-cyan-300 dark:border-cyan-500/20',
		email: 'bg-sky-50 text-sky-700 border-sky-200/70 dark:bg-sky-500/10 dark:text-sky-300 dark:border-sky-500/20',
		number: 'bg-violet-50 text-violet-700 border-violet-200/70 dark:bg-violet-500/10 dark:text-violet-300 dark:border-violet-500/20',
		password: 'bg-rose-50 text-rose-700 border-rose-200/70 dark:bg-rose-500/10 dark:text-rose-300 dark:border-rose-500/20',
		select: 'bg-amber-50 text-amber-700 border-amber-200/70 dark:bg-amber-500/10 dark:text-amber-300 dark:border-amber-500/20',
		radio: 'bg-amber-50 text-amber-700 border-amber-200/70 dark:bg-amber-500/10 dark:text-amber-300 dark:border-amber-500/20',
		checkbox: 'bg-amber-50 text-amber-700 border-amber-200/70 dark:bg-amber-500/10 dark:text-amber-300 dark:border-amber-500/20',
		multiselect: 'bg-amber-50 text-amber-700 border-amber-200/70 dark:bg-amber-500/10 dark:text-amber-300 dark:border-amber-500/20',
		datepicker: 'bg-emerald-50 text-emerald-700 border-emerald-200/70 dark:bg-emerald-500/10 dark:text-emerald-300 dark:border-emerald-500/20',
		timepicker: 'bg-emerald-50 text-emerald-700 border-emerald-200/70 dark:bg-emerald-500/10 dark:text-emerald-300 dark:border-emerald-500/20',
		datetimepicker: 'bg-emerald-50 text-emerald-700 border-emerald-200/70 dark:bg-emerald-500/10 dark:text-emerald-300 dark:border-emerald-500/20',
		daterange: 'bg-emerald-50 text-emerald-700 border-emerald-200/70 dark:bg-emerald-500/10 dark:text-emerald-300 dark:border-emerald-500/20',
		file: 'bg-orange-50 text-orange-700 border-orange-200/70 dark:bg-orange-500/10 dark:text-orange-300 dark:border-orange-500/20',
		image: 'bg-orange-50 text-orange-700 border-orange-200/70 dark:bg-orange-500/10 dark:text-orange-300 dark:border-orange-500/20',
		bool: 'bg-teal-50 text-teal-700 border-teal-200/70 dark:bg-teal-500/10 dark:text-teal-300 dark:border-teal-500/20',
		toggle: 'bg-teal-50 text-teal-700 border-teal-200/70 dark:bg-teal-500/10 dark:text-teal-300 dark:border-teal-500/20',
		group: 'bg-indigo-50 text-indigo-700 border-indigo-200/70 dark:bg-indigo-500/10 dark:text-indigo-300 dark:border-indigo-500/20',
		repeater: 'bg-indigo-50 text-indigo-700 border-indigo-200/70 dark:bg-indigo-500/10 dark:text-indigo-300 dark:border-indigo-500/20',
		relation: 'bg-pink-50 text-pink-700 border-pink-200/70 dark:bg-pink-500/10 dark:text-pink-300 dark:border-pink-500/20',
		autocomplete: 'bg-pink-50 text-pink-700 border-pink-200/70 dark:bg-pink-500/10 dark:text-pink-300 dark:border-pink-500/20'
	};

	let color = $derived(
		variant
			? variantMap[variant]
			: type
				? (fieldTypeMap[type] ?? variantMap.default)
				: variantMap.default
	);
</script>

<span
	class="inline-flex items-center gap-1 rounded-md border px-2 py-0.5 text-[11px] font-medium leading-4 {color} {cls}"
>
	{#if children}
		{@render children()}
	{:else}
		{type}
	{/if}
</span>
