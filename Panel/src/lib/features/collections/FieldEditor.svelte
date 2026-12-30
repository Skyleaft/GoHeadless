<script lang="ts">
	import { Collapsible, Toggle } from 'melt/builders';
	import { slide } from 'svelte/transition';
	import type { Field } from '$lib/types/collection';
	import { hasOptions, isStructuralType } from '$lib/types/collection';
	import FieldTypeSelector from './FieldTypeSelector.svelte';
	import FieldEditor from './FieldEditor.svelte';
	import { Badge, Button, Icon, MOTION } from '$lib/shared';

	interface Props {
		field: Field;
		depth?: number;
		onremove?: () => void;
	}

	let { field = $bindable(), depth = 0, onremove }: Props = $props();

	const uid = Math.random().toString(36).slice(2, 9);
	let keyManuallyEdited = $state(Boolean(field.key));

	const bodyCollapsible = new Collapsible({ open: true });
	const advancedCollapsible = new Collapsible({ open: false });

	const requiredToggle = new Toggle({
		value: () => Boolean(field.required),
		onValueChange: (v) => (field.required = v)
	});

	$effect(() => {
		if (field.searchable === undefined) field.searchable = true;
		if (field.internal === undefined) field.internal = false;
		if ((field.type === 'relation' || field.type === 'autocomplete') && !field.relation) {
			field.relation = { collection: '', field: '' };
		}
		if (field.is_array && !field.array_config) {
			field.array_config = { unique_items: false };
		}
	});

	function handleLabelInput(e: Event) {
		const val = (e.target as HTMLInputElement).value;
		field.label = val;
		if (!keyManuallyEdited) {
			field.key = val
				.toLowerCase()
				.trim()
				.replace(/[^a-z0-9]+/g, '_')
				.replace(/^_|_$/g, '');
		}
	}

	function addOption() {
		field.options = [...(field.options ?? []), { label: '', value: '' }];
	}

	function removeOption(i: number) {
		field.options = field.options?.filter((_, idx) => idx !== i);
	}

	function addSubField() {
		field.fields = [
			...(field.fields ?? []),
			{
				key: '',
				label: '',
				type: 'text',
				required: false,
				unique: false,
				is_array: false,
				array_config: { unique_items: false },
				searchable: true,
				internal: false
			}
		];
	}

	function removeSubField(i: number) {
		field.fields = field.fields?.filter((_, idx) => idx !== i);
	}
</script>

<div
	class="rounded-xl border border-[var(--border)] transition-colors {depth > 0
		? 'bg-[var(--surface-alt)]/70'
		: 'bg-[var(--surface)]'} {bodyCollapsible.open ? 'shadow-xs' : ''}"
	style="margin-left: {depth > 0 ? 16 : 0}px;"
>
	<!-- Field Header -->
	<div class="flex flex-wrap items-center gap-2.5 px-3.5 py-2.5 sm:flex-nowrap">
		<!-- Label -->
		<input
			value={field.label}
			oninput={handleLabelInput}
			placeholder="Field label"
			aria-label="Field label"
			class="h-9 min-w-[120px] flex-1 rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 text-sm text-[var(--text-primary)] placeholder:text-[var(--text-muted)] focus:border-[var(--brand)] focus:outline-none focus:ring-2 focus:ring-[var(--brand)]/20"
		/>

		<!-- Key -->
		<input
			bind:value={field.key}
			oninput={() => (keyManuallyEdited = true)}
			placeholder="field_key"
			aria-label="Field key"
			class="h-9 min-w-[120px] flex-1 rounded-lg border border-[var(--border)] bg-[var(--surface-alt)] px-3 font-mono text-xs text-[var(--text-primary)] placeholder:text-[var(--text-muted)] focus:border-[var(--brand)] focus:bg-[var(--surface)] focus:outline-none focus:ring-2 focus:ring-[var(--brand)]/20"
		/>

		<!-- Type Selector (Melt UI Popover) -->
		<div class="w-full shrink-0 sm:w-40">
			<FieldTypeSelector bind:value={field.type} />
		</div>

		<!-- Required Toggle (Melt UI Toggle) -->
		<button
			{...requiredToggle.trigger}
			type="button"
			title="Toggle required"
			class="inline-flex h-8 shrink-0 cursor-pointer items-center gap-1 rounded-lg border px-2.5 text-xs font-medium transition-colors {requiredToggle.value
				? 'border-[var(--brand)]/30 bg-[var(--brand-light)] text-[var(--brand)]'
				: 'border-[var(--border)] bg-[var(--surface)] text-[var(--text-muted)] hover:text-[var(--text-primary)]'}"
		>
			<span>Req</span>
		</button>

		<!-- Expand / Collapse (Melt UI Collapsible) -->
		<button
			{...bodyCollapsible.trigger}
			type="button"
			class="flex h-8 w-8 shrink-0 cursor-pointer items-center justify-center rounded-lg text-[var(--text-muted)] transition-colors hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)]"
			title={bodyCollapsible.open ? 'Collapse options' : 'Expand options'}
			aria-label={bodyCollapsible.open ? 'Collapse field options' : 'Expand field options'}
		>
			<Icon
				name="chevron-down"
				size={15}
				class="transition-transform duration-150 {bodyCollapsible.open ? 'rotate-180' : ''}"
			/>
		</button>

		<!-- Remove -->
		{#if onremove}
			<button
				type="button"
				onclick={onremove}
				class="flex h-8 w-8 shrink-0 cursor-pointer items-center justify-center rounded-lg text-[var(--text-muted)] transition-colors hover:bg-[var(--danger-bg)] hover:text-[var(--danger)]"
				title="Remove field"
				aria-label="Remove field"
			>
				<Icon name="trash" size={14} />
			</button>
		{/if}
	</div>

	<!-- Expanded Options -->
	{#if bodyCollapsible.open}
		<div
			{...bodyCollapsible.content}
			transition:slide={{ duration: MOTION.fast, easing: MOTION.easeOut }}
			class="border-t border-[var(--border)]"
		>
			<div class="grid grid-cols-1 gap-4 p-4 sm:grid-cols-2">
				<!-- Placeholder -->
				<div class="flex flex-col gap-1.5">
					<label for="placeholder-{uid}" class="text-xs font-medium text-[var(--text-secondary)]">
						Placeholder
					</label>
					<input
						id="placeholder-{uid}"
						bind:value={field.placeholder}
						placeholder="Shown inside empty input"
						class="h-8 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 text-sm text-[var(--text-primary)] placeholder:text-[var(--text-muted)] focus:border-[var(--brand)] focus:outline-none"
					/>
				</div>

				<!-- Description -->
				<div class="flex flex-col gap-1.5">
					<label for="desc-{uid}" class="text-xs font-medium text-[var(--text-secondary)]">
						Helper Text
					</label>
					<input
						id="desc-{uid}"
						bind:value={field.description}
						placeholder="Shown beneath the input"
						class="h-8 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] px-3 text-sm text-[var(--text-primary)] placeholder:text-[var(--text-muted)] focus:border-[var(--brand)] focus:outline-none"
					/>
				</div>

				<!-- Flags -->
				<div class="col-span-full flex flex-wrap items-center gap-5 pt-1">
					<label class="inline-flex cursor-pointer items-center gap-2 text-xs font-medium text-[var(--text-secondary)]">
						<input type="checkbox" bind:checked={field.unique} class="h-4 w-4 rounded accent-[var(--brand)]" />
						Unique
					</label>
					<label class="inline-flex cursor-pointer items-center gap-2 text-xs font-medium text-[var(--text-secondary)]">
						<input type="checkbox" bind:checked={field.searchable} class="h-4 w-4 rounded accent-[var(--brand)]" />
						Searchable
					</label>
					<label class="inline-flex cursor-pointer items-center gap-2 text-xs font-medium text-[var(--text-secondary)]">
						<input type="checkbox" bind:checked={field.internal} class="h-4 w-4 rounded accent-[var(--brand)]" />
						Internal only
					</label>
					<label class="inline-flex cursor-pointer items-center gap-2 text-xs font-medium text-[var(--text-secondary)]">
						<input type="checkbox" bind:checked={field.is_array} class="h-4 w-4 rounded accent-[var(--brand)]" />
						Multiple values (array)
					</label>
				</div>

				<!-- Array config -->
				{#if field.is_array && field.array_config}
					<div
						transition:slide={{ duration: MOTION.fast, easing: MOTION.easeOut }}
						class="col-span-full grid grid-cols-1 gap-3 rounded-lg border border-[var(--border)] bg-[var(--surface-alt)] p-3 sm:grid-cols-3"
					>
						<div class="flex flex-col gap-1">
							<label for="min-items-{uid}" class="text-[11px] font-medium text-[var(--text-muted)]">
								Min Items
							</label>
							<input
								id="min-items-{uid}"
								type="number"
								bind:value={field.array_config.min_items}
								class="h-8 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] px-2.5 text-sm"
							/>
						</div>
						<div class="flex flex-col gap-1">
							<label for="max-items-{uid}" class="text-[11px] font-medium text-[var(--text-muted)]">
								Max Items
							</label>
							<input
								id="max-items-{uid}"
								type="number"
								bind:value={field.array_config.max_items}
								class="h-8 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] px-2.5 text-sm"
							/>
						</div>
						<div class="flex items-end pb-1.5">
							<label class="inline-flex cursor-pointer items-center gap-2 text-xs font-medium text-[var(--text-secondary)]">
								<input
									type="checkbox"
									bind:checked={field.array_config.unique_items}
									class="h-4 w-4 rounded accent-[var(--brand)]"
								/>
								Unique items
							</label>
						</div>
					</div>
				{/if}

				<!-- Options (select/radio/multiselect/checkbox) -->
				{#if hasOptions(field.type)}
					<div class="col-span-full flex flex-col gap-2 rounded-lg border border-[var(--border)] bg-[var(--surface-alt)] p-3">
						<div class="flex items-center justify-between">
							<span class="text-xs font-semibold text-[var(--text-primary)]">Options</span>
							<Button type="button" variant="outline" size="sm" onclick={addOption}>
								<Icon name="plus" size={13} />
								Add Option
							</Button>
						</div>
						{#each field.options ?? [] as opt, i}
							<div class="flex items-center gap-2">
								<input
									bind:value={opt.label}
									placeholder="Label"
									class="h-8 flex-1 rounded-lg border border-[var(--border)] bg-[var(--surface)] px-2.5 text-sm"
								/>
								<input
									bind:value={opt.value}
									placeholder="value"
									class="h-8 flex-1 rounded-lg border border-[var(--border)] bg-[var(--surface)] px-2.5 font-mono text-xs"
								/>
								<button
									type="button"
									onclick={() => removeOption(i)}
									aria-label="Remove option"
									class="flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg text-[var(--text-muted)] transition-colors hover:bg-[var(--danger-bg)] hover:text-[var(--danger)]"
								>
									<Icon name="x" size={14} />
								</button>
							</div>
						{:else}
							<p class="py-1 text-xs text-[var(--text-muted)]">No options added yet.</p>
						{/each}
					</div>
				{/if}

				<!-- Relation config -->
				{#if (field.type === 'relation' || field.type === 'autocomplete') && field.relation}
					<div class="col-span-full grid grid-cols-1 gap-3 rounded-lg border border-[var(--border)] bg-[var(--surface-alt)] p-3 sm:grid-cols-2">
						<div class="flex flex-col gap-1">
							<label for="rel-coll-{uid}" class="text-[11px] font-medium text-[var(--text-muted)]">
								Related Collection Slug
							</label>
							<input
								id="rel-coll-{uid}"
								bind:value={field.relation.collection}
								placeholder="e.g. authors"
								class="h-8 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] px-2.5 font-mono text-xs"
							/>
						</div>
						<div class="flex flex-col gap-1">
							<label for="rel-field-{uid}" class="text-[11px] font-medium text-[var(--text-muted)]">
								Display Field Key
							</label>
							<input
								id="rel-field-{uid}"
								bind:value={field.relation.field}
								placeholder="e.g. name"
								class="h-8 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] px-2.5 font-mono text-xs"
							/>
						</div>
					</div>
				{/if}

				<!-- Advanced: Conditional logic & Validation (Melt UI Collapsible) -->
				<div class="col-span-full">
					<button
						{...advancedCollapsible.trigger}
						type="button"
						class="inline-flex cursor-pointer items-center gap-1.5 text-xs font-medium text-[var(--text-muted)] transition-colors hover:text-[var(--brand)]"
					>
						<Icon
							name="chevron-down"
							size={13}
							class="transition-transform duration-150 {advancedCollapsible.open ? 'rotate-180' : ''}"
						/>
						<span>Conditional Logic & Validation</span>
					</button>

					{#if advancedCollapsible.open}
						<div
							{...advancedCollapsible.content}
							transition:slide={{ duration: MOTION.fast, easing: MOTION.easeOut }}
							class="mt-3 grid grid-cols-1 gap-3 rounded-lg border border-[var(--border)] bg-[var(--surface-alt)] p-3.5 sm:grid-cols-2"
						>
							<div class="flex flex-col gap-1">
								<label for="show-if-field-{uid}" class="text-[11px] font-medium text-[var(--text-muted)]">
									Show if field key
								</label>
								<input
									id="show-if-field-{uid}"
									value={field.logic?.show_if?.field ?? ''}
									oninput={(e) => {
										const v = (e.target as HTMLInputElement).value;
										field.logic = {
											show_if: { field: v, equals: field.logic?.show_if?.equals ?? '' }
										};
									}}
									placeholder="other_field_key"
									class="h-8 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] px-2.5 font-mono text-xs"
								/>
							</div>
							<div class="flex flex-col gap-1">
								<label for="show-if-val-{uid}" class="text-[11px] font-medium text-[var(--text-muted)]">
									Equals value
								</label>
								<input
									id="show-if-val-{uid}"
									value={field.logic?.show_if?.equals ?? ''}
									oninput={(e) => {
										const v = (e.target as HTMLInputElement).value;
										field.logic = {
											show_if: { field: field.logic?.show_if?.field ?? '', equals: v }
										};
									}}
									placeholder="true / value"
									class="h-8 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] px-2.5 text-xs"
								/>
							</div>
							<div class="flex flex-col gap-1">
								<label for="min-len-{uid}" class="text-[11px] font-medium text-[var(--text-muted)]">
									Min length
								</label>
								<input
									id="min-len-{uid}"
									type="number"
									value={field.validation?.min_length ?? ''}
									oninput={(e) => {
										const v = parseInt((e.target as HTMLInputElement).value);
										field.validation = { ...field.validation, min_length: isNaN(v) ? undefined : v };
									}}
									class="h-8 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] px-2.5 text-xs"
								/>
							</div>
							<div class="flex flex-col gap-1">
								<label for="max-len-{uid}" class="text-[11px] font-medium text-[var(--text-muted)]">
									Max length
								</label>
								<input
									id="max-len-{uid}"
									type="number"
									value={field.validation?.max_length ?? ''}
									oninput={(e) => {
										const v = parseInt((e.target as HTMLInputElement).value);
										field.validation = { ...field.validation, max_length: isNaN(v) ? undefined : v };
									}}
									class="h-8 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] px-2.5 text-xs"
								/>
							</div>
							<div class="flex flex-col gap-1 sm:col-span-2">
								<label for="regex-{uid}" class="text-[11px] font-medium text-[var(--text-muted)]">
									Regex pattern
								</label>
								<input
									id="regex-{uid}"
									value={field.validation?.regex ?? ''}
									oninput={(e) => {
										field.validation = {
											...field.validation,
											regex: (e.target as HTMLInputElement).value
										};
									}}
									placeholder="^[a-z]+$"
									class="h-8 w-full rounded-lg border border-[var(--border)] bg-[var(--surface)] px-2.5 font-mono text-xs"
								/>
							</div>
						</div>
					{/if}
				</div>
			</div>

			<!-- Sub-fields for structural types -->
			{#if isStructuralType(field.type) && field.type !== 'section'}
				<div class="border-t border-[var(--border)] p-4">
					<div class="mb-3 flex items-center justify-between">
						<div class="flex items-center gap-2">
							<span class="text-xs font-semibold text-[var(--text-primary)]">Sub-fields</span>
							<Badge variant="default">{field.fields?.length ?? 0}</Badge>
						</div>
						<Button type="button" variant="outline" size="sm" onclick={addSubField}>
							<Icon name="plus" size={13} />
							Add Sub-field
						</Button>
					</div>
					<div class="flex flex-col gap-2">
						{#each field.fields ?? [] as _, i}
							<FieldEditor
								bind:field={field.fields![i]}
								depth={depth + 1}
								onremove={() => removeSubField(i)}
							/>
						{/each}
					</div>
				</div>
			{/if}
		</div>
	{/if}
</div>
