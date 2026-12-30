<script lang="ts">
	import { Popover } from 'melt/builders';
	import { fade, fly } from 'svelte/transition';
	import type { FieldType } from '$lib/types/collection';
	import { FIELD_TYPE_GROUPS } from '$lib/types/collection';
	import { Badge, Icon, MOTION } from '$lib/shared';

	interface Props {
		value?: FieldType;
		onchange?: (type: FieldType) => void;
	}

	let { value = $bindable('text' as FieldType), onchange }: Props = $props();

	let search = $state('');

	const popover = new Popover({
		forceVisible: true,
		closeOnEscape: true,
		closeOnOutsideClick: true,
		onOpenChange: (open) => {
			if (!open) search = '';
		}
	});

	let filteredGroups = $derived.by(() => {
		const q = search.trim().toLowerCase();
		if (!q) return FIELD_TYPE_GROUPS;
		return FIELD_TYPE_GROUPS.map((group) => ({
			...group,
			types: group.types.filter(
				(t) =>
					t.label.toLowerCase().includes(q) ||
					t.value.toLowerCase().includes(q) ||
					group.label.toLowerCase().includes(q)
			)
		})).filter((g) => g.types.length > 0);
	});

	function select(type: FieldType) {
		value = type;
		onchange?.(type);
		popover.open = false;
	}
</script>

<button
	{...popover.trigger}
	type="button"
	class="flex h-9 w-full cursor-pointer items-center justify-between gap-2 rounded-lg border bg-[var(--surface)] px-2.5 text-sm transition-colors {popover.open
		? 'border-[var(--brand)] ring-2 ring-[var(--brand)]/20'
		: 'border-[var(--border)] hover:border-[var(--border-strong)]'}"
>
	<Badge type={value} />
	<Icon
		name="chevron-down"
		size={14}
		class="text-[var(--text-muted)] transition-transform duration-150 {popover.open
			? 'rotate-180'
			: ''}"
	/>
</button>

{#if popover.open}
	<div
		{...popover.content}
		in:fly={{ y: -4, duration: MOTION.fast, easing: MOTION.easeOut }}
		out:fade={{ duration: 100 }}
		class="z-50 flex w-80 max-h-96 flex-col overflow-hidden rounded-xl border border-[var(--border)] bg-[var(--surface)] shadow-xl"
	>
		<!-- Search bar -->
		<div class="border-b border-[var(--border)] p-2">
			<div class="relative">
				<Icon
					name="search"
					size={14}
					class="pointer-events-none absolute top-1/2 left-2.5 -translate-y-1/2 text-[var(--text-muted)]"
				/>
				<input
					type="text"
					bind:value={search}
					placeholder="Search field types…"
					class="h-8 w-full rounded-lg border border-[var(--border)] bg-[var(--surface-alt)] pr-3 pl-8 text-xs text-[var(--text-primary)] placeholder:text-[var(--text-muted)] focus:border-[var(--brand)] focus:outline-none"
					autocomplete="off"
				/>
			</div>
		</div>

		<!-- Grouped options -->
		<div class="flex-1 overflow-y-auto p-2">
			{#each filteredGroups as group (group.label)}
				<div class="mb-2.5 last:mb-0">
					<p class="section-title px-2 py-1">{group.label}</p>
					<div class="grid grid-cols-2 gap-1">
						{#each group.types as item (item.value)}
							{@const selected = value === item.value}
							<button
								type="button"
								onclick={() => select(item.value)}
								class="flex cursor-pointer items-center justify-between gap-1.5 rounded-lg px-2 py-1.5 text-left text-xs transition-colors {selected
									? 'bg-[var(--brand-light)] font-medium text-[var(--brand)]'
									: 'text-[var(--text-primary)] hover:bg-[var(--surface-alt)]'}"
							>
								<span class="flex min-w-0 items-center gap-1.5">
									<span class="shrink-0">{item.icon}</span>
									<span class="truncate">{item.label}</span>
								</span>
								{#if selected}
									<Icon name="check" size={12} strokeWidth={2.5} />
								{/if}
							</button>
						{/each}
					</div>
				</div>
			{:else}
				<p class="px-3 py-6 text-center text-xs text-[var(--text-muted)]">
					No field types match "{search}"
				</p>
			{/each}
		</div>
	</div>
{/if}
