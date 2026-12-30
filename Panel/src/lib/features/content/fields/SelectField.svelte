<script lang="ts">
	import { RadioGroup, Select as MeltSelect, Toggle } from 'melt/builders';
	import { fade, fly } from 'svelte/transition';
	import type { Field } from '$lib/types/collection';
	import BaseField from './BaseField.svelte';
	import Select from '$lib/shared/Select.svelte';
	import Icon from '$lib/shared/Icon.svelte';
	import { MOTION } from '$lib/shared/motion';

	interface Props {
		field: Field;
		data: any;
	}

	let { field, data = $bindable() }: Props = $props();

	// Melt RadioGroup for `radio`
	const radioGroup = new RadioGroup({
		value: () => (data != null ? String(data) : ''),
		onValueChange: (v) => {
			data = v;
		},
		name: () => field.key
	});

	// Melt Toggle for `checkbox`
	const checkboxToggle = new Toggle({
		value: () => Boolean(data),
		onValueChange: (v) => {
			data = v;
		}
	});

	// Melt multi-Select for `multiselect`
	const multiSelect = new MeltSelect<string, true>({
		multiple: true,
		value: () => (Array.isArray(data) ? data.map(String) : []),
		onValueChange: (v) => {
			data = Array.from(v);
		},
		forceVisible: true
	});

	let multiSelectedLabels = $derived.by(() => {
		const selected = Array.isArray(data) ? data.map(String) : [];
		return (field.options ?? [])
			.filter((o) => selected.includes(String(o.value)))
			.map((o) => o.label);
	});
</script>

<BaseField {field}>
	{#snippet children({ id })}
		{#if field.type === 'select'}
			<Select
				{id}
				bind:value={data}
				options={(field.options ?? []).map((opt) => ({
					value: String(opt.value),
					label: opt.label
				}))}
				placeholder="Select an option…"
			/>

		{:else if field.type === 'radio'}
			<div {...radioGroup.root} class="flex flex-col gap-2">
				{#each field.options ?? [] as opt (opt.value)}
					{@const item = radioGroup.getItem(String(opt.value))}
					<button
						{...item.attrs}
						type="button"
						class="flex cursor-pointer items-center gap-2.5 rounded-lg border px-3 py-2 text-left text-sm transition-colors {item.checked
							? 'border-[var(--brand)] bg-[var(--brand-light)] text-[var(--brand)]'
							: 'border-[var(--border)] bg-[var(--surface)] text-[var(--text-secondary)] hover:bg-[var(--surface-alt)]'}"
					>
						<span
							class="flex h-4 w-4 shrink-0 items-center justify-center rounded-full border {item.checked
								? 'border-[var(--brand)] bg-[var(--brand)]'
								: 'border-[var(--border-strong)] bg-[var(--surface)]'}"
						>
							{#if item.checked}
								<span class="h-1.5 w-1.5 rounded-full bg-white"></span>
							{/if}
						</span>
						<span class="font-medium">{opt.label}</span>
					</button>
				{/each}
				<input {...radioGroup.hiddenInput} />
			</div>

		{:else if field.type === 'checkbox'}
			<button
				{...checkboxToggle.trigger}
				{id}
				type="button"
				class="flex cursor-pointer items-center gap-2.5 rounded-lg py-1 text-left text-sm"
			>
				<span
					class="flex h-4 w-4 shrink-0 items-center justify-center rounded border transition-colors {checkboxToggle.value
						? 'border-[var(--brand)] bg-[var(--brand)] text-white'
						: 'border-[var(--border-strong)] bg-[var(--surface)]'}"
				>
					{#if checkboxToggle.value}
						<Icon name="check" size={11} strokeWidth={3} />
					{/if}
				</span>
				<span class="font-medium text-[var(--text-primary)]">{field.label}</span>
			</button>
			<input {...checkboxToggle.hiddenInput} />

		{:else if field.type === 'multiselect'}
			<button
				{...multiSelect.trigger}
				{id}
				type="button"
				class="flex min-h-9 w-full cursor-pointer items-center justify-between gap-2 rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 py-1.5 text-left text-sm transition-colors hover:border-[var(--border-strong)] focus:border-[var(--brand)] focus:outline-none focus:ring-2 focus:ring-[var(--brand)]/20"
			>
				<div class="flex flex-wrap gap-1.5">
					{#each multiSelectedLabels as lbl}
						<span class="rounded-md bg-[var(--brand-light)] px-2 py-0.5 text-xs font-medium text-[var(--brand)]">
							{lbl}
						</span>
					{:else}
						<span class="text-[var(--text-muted)]">Select options…</span>
					{/each}
				</div>
				<Icon
					name="chevron-down"
					size={15}
					class="text-[var(--text-muted)] transition-transform duration-150 {multiSelect.open ? 'rotate-180' : ''}"
				/>
			</button>

			{#if multiSelect.open}
				<div
					{...multiSelect.content}
					in:fly={{ y: -4, duration: MOTION.fast, easing: MOTION.easeOut }}
					out:fade={{ duration: 100 }}
					class="z-50 max-h-64 overflow-y-auto rounded-xl border border-[var(--border)] bg-[var(--surface)] p-1 shadow-lg"
				>
					{#each field.options ?? [] as opt (opt.value)}
						{@const val = String(opt.value)}
						{@const selected = multiSelect.isSelected(val)}
						<div
							{...multiSelect.getOption(val, opt.label)}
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
		{/if}
	{/snippet}
</BaseField>
