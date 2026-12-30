<script lang="ts">
	interface Props {
		id?: string;
		label?: string;
		description?: string;
		error?: string;
		type?: string;
		value?: string | number;
		placeholder?: string;
		required?: boolean;
		disabled?: boolean;
		autocomplete?: string;
		class?: string;
		inputClass?: string;
		onchange?: (e: Event) => void;
		oninput?: (e: Event) => void;
	}

	let {
		id,
		label,
		description,
		error,
		type = 'text',
		value = $bindable(''),
		placeholder,
		required = false,
		disabled = false,
		autocomplete,
		class: cls = '',
		inputClass = '',
		onchange,
		oninput
	}: Props = $props();

	const fallbackId = `input-${Math.random().toString(36).slice(2, 9)}`;
	const inputId = $derived(id ?? fallbackId);
</script>

<div class="flex flex-col gap-1.5 {cls}">
	{#if label}
		<label
			for={inputId}
			class="text-xs font-medium text-[var(--text-primary)]"
		>
			{label}
			{#if required}<span class="ml-0.5 text-[var(--danger)]">*</span>{/if}
		</label>
	{/if}

	<input
		id={inputId}
		{type}
		{placeholder}
		{required}
		{disabled}
		autocomplete={autocomplete as any}
		bind:value
		{onchange}
		{oninput}
		class="h-9 w-full rounded-lg border bg-[var(--surface)] px-3 text-sm text-[var(--text-primary)] placeholder:text-[var(--text-muted)] transition-colors duration-150 focus:outline-none focus:ring-2 disabled:cursor-not-allowed disabled:opacity-60 {error
			? 'border-[var(--danger)] focus:border-[var(--danger)] focus:ring-[var(--danger)]/20'
			: 'border-[var(--border)] hover:border-[var(--border-strong)] focus:border-[var(--brand)] focus:ring-[var(--brand)]/20'} {inputClass}"
	/>

	{#if error}
		<p class="text-xs text-[var(--danger)]">{error}</p>
	{:else if description}
		<p class="text-xs text-[var(--text-muted)]">{description}</p>
	{/if}
</div>
