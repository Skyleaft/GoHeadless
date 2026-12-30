<script lang="ts">
	import { flip } from 'svelte/animate';
	import { fade, scale } from 'svelte/transition';
	import Icon from './Icon.svelte';
	import { MOTION } from './motion';

	interface Props {
		value: string[];
		placeholder?: string;
		unique?: boolean;
		minItems?: number;
		maxItems?: number;
		disabled?: boolean;
		onchange?: (val: string[]) => void;
	}

	let {
		value = $bindable([]),
		placeholder = 'Type and press Enter…',
		unique = true,
		minItems,
		maxItems,
		disabled = false,
		onchange
	}: Props = $props();

	let inputValue = $state('');
	let inputEl: HTMLInputElement | undefined = $state();
	let hint = $state<string | null>(null);
	let hintTimer: ReturnType<typeof setTimeout> | undefined;

	let atLimit = $derived(maxItems !== undefined && maxItems > 0 && value.length >= maxItems);

	function showHint(msg: string) {
		hint = msg;
		clearTimeout(hintTimer);
		hintTimer = setTimeout(() => {
			hint = null;
		}, 2000);
	}

	function addRaw(raw: string) {
		const parts = raw
			.split(/[,\n]+/)
			.map((s) => s.trim())
			.filter(Boolean);
		if (parts.length === 0) return;

		let next = [...value];
		let skippedDup = false;
		let hitMax = false;

		for (const part of parts) {
			if (maxItems !== undefined && maxItems > 0 && next.length >= maxItems) {
				hitMax = true;
				break;
			}
			if (unique && next.includes(part)) {
				skippedDup = true;
				continue;
			}
			next.push(part);
		}

		if (next.length !== value.length) {
			value = next;
			onchange?.(value);
		}

		if (hitMax) {
			showHint(`Maximum ${maxItems} item${maxItems !== 1 ? 's' : ''} allowed`);
		} else if (skippedDup && parts.length === 1) {
			showHint(`"${parts[0]}" is already added`);
		}
	}

	function addTag() {
		if (!inputValue.trim()) return;
		addRaw(inputValue);
		inputValue = '';
	}

	function removeTag(index: number) {
		if (disabled) return;
		value = value.filter((_, i) => i !== index);
		onchange?.(value);
	}

	function clearAll() {
		if (disabled) return;
		value = [];
		onchange?.(value);
		inputEl?.focus();
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Enter' || e.key === ',') {
			e.preventDefault();
			addTag();
		} else if (e.key === 'Backspace' && !inputValue && value.length > 0) {
			removeTag(value.length - 1);
		}
	}

	function handlePaste(e: ClipboardEvent) {
		const pasted = e.clipboardData?.getData('text') ?? '';
		if (pasted.includes(',') || pasted.includes('\n')) {
			e.preventDefault();
			addRaw(pasted);
			inputValue = '';
		}
	}
</script>

<div class="flex flex-col gap-1.5">
	<!-- svelte-ignore a11y_click_events_have_key_events -->
	<!-- svelte-ignore a11y_no_static_element_interactions -->
	<div
		onclick={() => inputEl?.focus()}
		class="flex min-h-[42px] w-full flex-wrap items-center gap-1.5 rounded-lg border border-[var(--border)] bg-[var(--surface)] px-2.5 py-1.5 transition-colors hover:border-[var(--border-strong)] focus-within:border-[var(--brand)] focus-within:ring-2 focus-within:ring-[var(--brand)]/20 {disabled
			? 'cursor-not-allowed opacity-60'
			: 'cursor-text'}"
	>
		{#each value as tag, i (`${tag}-${i}`)}
			<span
				animate:flip={{ duration: MOTION.fast, easing: MOTION.easeOut }}
				in:scale={{ start: 0.88, duration: MOTION.fast, easing: MOTION.easeOut }}
				out:fade={{ duration: 100 }}
				class="inline-flex max-w-full items-center gap-1 rounded-md border border-[var(--brand)]/20 bg-[var(--brand-light)] px-2 py-0.5 text-xs font-medium text-[var(--brand)]"
			>
				<span class="truncate">{tag}</span>
				{#if !disabled}
					<button
						type="button"
						onclick={(e) => {
							e.stopPropagation();
							removeTag(i);
						}}
						aria-label="Remove {tag}"
						class="flex h-3.5 w-3.5 shrink-0 cursor-pointer items-center justify-center rounded-sm transition-colors hover:bg-[var(--brand)]/20"
					>
						<Icon name="x" size={11} strokeWidth={2.5} />
					</button>
				{/if}
			</span>
		{/each}

		{#if !atLimit && !disabled}
			<input
				bind:this={inputEl}
				type="text"
				bind:value={inputValue}
				onkeydown={handleKeydown}
				onpaste={handlePaste}
				onblur={addTag}
				placeholder={value.length === 0 ? placeholder : 'Add another…'}
				class="h-7 min-w-[140px] flex-1 border-0 bg-transparent px-1 py-0 text-sm text-[var(--text-primary)] placeholder:text-[var(--text-muted)] focus:border-0 focus:shadow-none focus:outline-none"
			/>
		{/if}

		{#if inputValue.trim() && !atLimit && !disabled}
			<button
				type="button"
				onclick={(e) => {
					e.stopPropagation();
					addTag();
				}}
				class="inline-flex h-6 shrink-0 cursor-pointer items-center gap-1 rounded-md bg-[var(--brand)] px-2 text-[11px] font-medium text-white transition-colors hover:bg-[var(--brand-hover)]"
			>
				<Icon name="plus" size={11} strokeWidth={2.5} />
				Add
			</button>
		{/if}
	</div>

	<!-- Footer hint row -->
	<div class="flex items-center justify-between gap-2 px-0.5 text-[11px]">
		{#if hint}
			<span in:fade={{ duration: 100 }} class="font-medium text-[var(--warning)]">{hint}</span>
		{:else if atLimit}
			<span class="text-[var(--text-muted)]">Limit reached ({value.length}/{maxItems})</span>
		{:else}
			<span class="text-[var(--text-muted)]">
				Press <kbd class="rounded border border-[var(--border)] bg-[var(--surface-alt)] px-1 font-mono text-[10px]">Enter</kbd> or paste comma-separated values
			</span>
		{/if}

		<div class="flex shrink-0 items-center gap-2 text-[var(--text-muted)]">
			{#if value.length > 0}
				<span>
					{value.length}{#if maxItems} / {maxItems}{/if} item{value.length !== 1 ? 's' : ''}
				</span>
			{:else if minItems}
				<span>Min {minItems}</span>
			{/if}
			{#if value.length > 1 && !disabled}
				<button
					type="button"
					onclick={clearAll}
					class="cursor-pointer font-medium transition-colors hover:text-[var(--danger)]"
				>
					Clear all
				</button>
			{/if}
		</div>
	</div>
</div>
