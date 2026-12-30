<script lang="ts">
	import { Select } from 'melt/builders';
	import { fade, fly } from 'svelte/transition';
	import Icon from './Icon.svelte';
	import { MOTION } from './motion';

	export interface SelectOption {
		value: string;
		label: string;
	}

	interface Props {
		id?: string;
		label?: string;
		description?: string;
		error?: string;
		value?: string;
		options: SelectOption[];
		placeholder?: string;
		required?: boolean;
		disabled?: boolean;
		class?: string;
		onchange?: (value: string) => void;
	}

	let {
		id,
		label,
		description,
		error,
		value = $bindable(''),
		options,
		placeholder = 'Select an option…',
		required = false,
		disabled = false,
		class: cls = '',
		onchange
	}: Props = $props();

	const select = new Select<string>({
		value: () => value || undefined,
		onValueChange: (v) => {
			const next = v ?? '';
			value = next;
			onchange?.(next);
		},
		forceVisible: true
	});

	let selectedLabel = $derived(options.find((o) => o.value === value)?.label ?? '');
</script>

<div class="flex flex-col gap-1.5 {cls}">
	{#if label}
		<label
			{...select.label}
			for={id ?? select.ids.trigger}
			class="text-xs font-medium text-[var(--text-primary)]"
		>
			{label}
			{#if required}<span class="ml-0.5 text-[var(--danger)]">*</span>{/if}
		</label>
	{/if}

	<button
		{...select.trigger}
		id={id ?? select.ids.trigger}
		type="button"
		{disabled}
		class="flex h-9 w-full cursor-pointer items-center justify-between gap-2 rounded-lg border bg-[var(--surface)] px-3 text-left text-sm transition-colors duration-150 focus:outline-none focus:ring-2 disabled:cursor-not-allowed disabled:opacity-60 {error
			? 'border-[var(--danger)] focus:border-[var(--danger)] focus:ring-[var(--danger)]/20'
			: 'border-[var(--border)] hover:border-[var(--border-strong)] focus:border-[var(--brand)] focus:ring-[var(--brand)]/20'}"
	>
		<span class="truncate {selectedLabel ? 'text-[var(--text-primary)]' : 'text-[var(--text-muted)]'}">
			{selectedLabel || placeholder}
		</span>
		<Icon
			name="chevron-down"
			size={15}
			class="text-[var(--text-muted)] transition-transform duration-150 {select.open ? 'rotate-180' : ''}"
		/>
	</button>

	{#if select.open}
		<div
			{...select.content}
			in:fly={{ y: -4, duration: MOTION.fast, easing: MOTION.easeOut }}
			out:fade={{ duration: 100 }}
			class="z-50 max-h-64 overflow-y-auto rounded-xl border border-[var(--border)] bg-[var(--surface)] p-1 shadow-lg"
		>
			{#each options as opt (opt.value)}
				{@const selected = select.isSelected(opt.value)}
				<div
					{...select.getOption(opt.value, opt.label)}
					class="flex cursor-pointer items-center justify-between rounded-lg px-2.5 py-2 text-sm transition-colors select-none {selected
						? 'bg-[var(--brand-light)] font-medium text-[var(--brand)]'
						: 'text-[var(--text-primary)] data-[highlighted]:bg-[var(--surface-alt)]'}"
				>
					<span class="truncate">{opt.label}</span>
					{#if selected}
						<Icon name="check" size={14} strokeWidth={2.25} />
					{/if}
				</div>
			{:else}
				<div class="px-3 py-2 text-xs text-[var(--text-muted)]">No options available</div>
			{/each}
		</div>
	{/if}

	{#if error}
		<p class="text-xs text-[var(--danger)]">{error}</p>
	{:else if description}
		<p class="text-xs text-[var(--text-muted)]">{description}</p>
	{/if}
</div>
