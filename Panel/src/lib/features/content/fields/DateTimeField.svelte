<script lang="ts">
	import { Popover, Toggle } from 'melt/builders';
	import { fade, fly } from 'svelte/transition';
	import type { Field } from '$lib/types/collection';
	import BaseField from './BaseField.svelte';
	import { Badge, Icon, MOTION } from '$lib/shared';

	interface Props {
		field: Field;
		data: any;
	}

	let { field, data = $bindable() }: Props = $props();

	const WEEKDAYS = ['Su', 'Mo', 'Tu', 'We', 'Th', 'Fr', 'Sa'];
	const MONTHS = [
		'January', 'February', 'March', 'April', 'May', 'June',
		'July', 'August', 'September', 'October', 'November', 'December'
	];

	function pad(n: number) {
		return String(n).padStart(2, '0');
	}

	function toDateStr(d: Date) {
		return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
	}

	function parseDateStr(str: string): Date | null {
		if (!str || !/^\d{4}-\d{2}-\d{2}/.test(str)) return null;
		const [y, m, d] = str.slice(0, 10).split('-').map(Number);
		const dt = new Date(y, m - 1, d);
		return Number.isNaN(dt.getTime()) ? null : dt;
	}

	function formatDisplay(str: string): string {
		const dt = parseDateStr(str);
		if (!dt) return '';
		return dt.toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
	}

	function toTimeStr(d: Date) {
		return `${pad(d.getHours())}:${pad(d.getMinutes())}`;
	}

	const popover = new Popover({
		forceVisible: true,
		closeOnEscape: true,
		closeOnOutsideClick: true
	});

	let _start = $state('');
	let _end = $state('');
	let _toNow = $state(false);
	let _time = $state('09:00');
	let selectingEnd = $state(false);
	let hoveredDate = $state('');

	const toNowToggle = new Toggle({
		value: () => _toNow,
		onValueChange: (v) => {
			_toNow = v;
			if (v) {
				_end = '';
				selectingEnd = false;
				data = { start: _start, end: 'now' };
			} else {
				data = { start: _start, end: '' };
				selectingEnd = Boolean(_start);
			}
		}
	});

	const todayStr = toDateStr(new Date());
	let viewYear = $state(new Date().getFullYear());
	let viewMonth = $state(new Date().getMonth());

	// Sync external data into local state
	$effect(() => {
		if (field.type === 'daterange') {
			if (data && typeof data === 'object') {
				_start = data.start || '';
				if (data.end === 'now') {
					_toNow = true;
					_end = '';
				} else {
					_toNow = false;
					_end = data.end || '';
				}
			} else {
				_start = '';
				_end = '';
				_toNow = false;
			}
		} else if (field.type === 'datetimepicker' && typeof data === 'string' && data.includes('T')) {
			_time = data.split('T')[1]?.slice(0, 5) || '09:00';
		}
	});

	function jumpToDate(dateStr: string) {
		const dt = parseDateStr(dateStr) ?? new Date();
		viewYear = dt.getFullYear();
		viewMonth = dt.getMonth();
	}

	function prevMonth() {
		if (viewMonth === 0) {
			viewMonth = 11;
			viewYear -= 1;
		} else {
			viewMonth -= 1;
		}
	}

	function nextMonth() {
		if (viewMonth === 11) {
			viewMonth = 0;
			viewYear += 1;
		} else {
			viewMonth += 1;
		}
	}

	let calendarDays = $derived.by(() => {
		const firstDay = new Date(viewYear, viewMonth, 1).getDay();
		const daysInMonth = new Date(viewYear, viewMonth + 1, 0).getDate();
		const daysInPrev = new Date(viewYear, viewMonth, 0).getDate();

		const cells: { date: string; day: number; outside: boolean }[] = [];

		for (let i = firstDay - 1; i >= 0; i--) {
			const d = new Date(viewYear, viewMonth - 1, daysInPrev - i);
			cells.push({ date: toDateStr(d), day: d.getDate(), outside: true });
		}
		for (let d = 1; d <= daysInMonth; d++) {
			const dt = new Date(viewYear, viewMonth, d);
			cells.push({ date: toDateStr(dt), day: d, outside: false });
		}
		const remaining = 42 - cells.length;
		for (let d = 1; d <= remaining; d++) {
			const dt = new Date(viewYear, viewMonth + 1, d);
			cells.push({ date: toDateStr(dt), day: d, outside: true });
		}
		return cells;
	});

	let selectedSingleDate = $derived(
		field.type === 'datetimepicker' && typeof data === 'string'
			? data.slice(0, 10)
			: typeof data === 'string'
				? data.slice(0, 10)
				: ''
	);

	function handleDayClick(dateStr: string) {
		if (field.type === 'daterange') {
			if (_toNow) {
				_start = dateStr;
				data = { start: _start, end: 'now' };
			} else if (!selectingEnd || !_start || dateStr < _start) {
				_start = dateStr;
				_end = '';
				selectingEnd = true;
				data = { start: _start, end: '' };
			} else {
				_end = dateStr;
				selectingEnd = false;
				data = { start: _start, end: _end };
				popover.open = false;
			}
		} else if (field.type === 'datetimepicker') {
			data = `${dateStr}T${_time || '09:00'}`;
		} else {
			data = dateStr;
			popover.open = false;
		}
	}

	function handleTimeChange(e: Event) {
		const val = (e.target as HTMLInputElement).value;
		_time = val;
		if (field.type === 'datetimepicker' && selectedSingleDate) {
			data = `${selectedSingleDate}T${val || '00:00'}`;
		}
	}

	function setPresetToday() {
		const now = new Date();
		const s = toDateStr(now);
		if (field.type === 'daterange') {
			_start = s;
			_end = s;
			_toNow = false;
			selectingEnd = false;
			data = { start: s, end: s };
			popover.open = false;
		} else if (field.type === 'datetimepicker') {
			_time = toTimeStr(now);
			data = `${s}T${_time}`;
		} else if (field.type === 'timepicker') {
			data = toTimeStr(now);
		} else {
			data = s;
			popover.open = false;
		}
	}

	function setRangePreset(preset: '7d' | 'month') {
		const now = new Date();
		if (preset === '7d') {
			const start = new Date(now);
			start.setDate(now.getDate() - 6);
			_start = toDateStr(start);
			_end = toDateStr(now);
		} else {
			const start = new Date(now.getFullYear(), now.getMonth(), 1);
			const end = new Date(now.getFullYear(), now.getMonth() + 1, 0);
			_start = toDateStr(start);
			_end = toDateStr(end);
		}
		_toNow = false;
		selectingEnd = false;
		data = { start: _start, end: _end };
		jumpToDate(_start);
		popover.open = false;
	}

	function clearValue() {
		if (field.type === 'daterange') {
			_start = '';
			_end = '';
			_toNow = false;
			selectingEnd = false;
			data = { start: '', end: '' };
		} else {
			data = '';
		}
	}

	let effectiveEnd = $derived(_toNow ? todayStr : _end);

	function isInRange(dateStr: string): boolean {
		if (field.type !== 'daterange' || !_start) return false;
		const endRef = effectiveEnd || (selectingEnd && hoveredDate >= _start ? hoveredDate : '');
		if (!endRef) return false;
		return dateStr > _start && dateStr < endRef;
	}

	function isRangeEdge(dateStr: string): boolean {
		if (field.type !== 'daterange') return false;
		return dateStr === _start || dateStr === effectiveEnd;
	}

	let rangeDays = $derived.by(() => {
		if (field.type !== 'daterange' || !_start || !effectiveEnd || effectiveEnd < _start) return null;
		const ms = new Date(effectiveEnd).getTime() - new Date(_start).getTime();
		return Math.round(ms / 86400000) + 1;
	});

	let triggerLabel = $derived.by(() => {
		if (field.type === 'daterange') {
			if (_start && _toNow) return `${formatDisplay(_start)} → Present`;
			if (_toNow) return 'Select start date → Present';
			if (_start && _end) return `${formatDisplay(_start)} → ${formatDisplay(_end)}`;
			if (_start) return `${formatDisplay(_start)} → Select end date…`;
			return field.placeholder || 'Select date range…';
		}
		if (field.type === 'datetimepicker') {
			if (selectedSingleDate) return `${formatDisplay(selectedSingleDate)} · ${_time}`;
			return field.placeholder || 'Select date & time…';
		}
		if (selectedSingleDate) return formatDisplay(selectedSingleDate);
		return field.placeholder || 'Select date…';
	});

	const HOURS = Array.from({ length: 24 }, (_, i) => pad(i));
	const MINUTES = Array.from({ length: 60 }, (_, i) => pad(i));

	const timePopover = new Popover({
		forceVisible: true,
		closeOnEscape: true,
		closeOnOutsideClick: true
	});

	let currentHour = $derived.by(() => {
		const raw = field.type === 'timepicker' ? String(data ?? '') : _time;
		return raw.includes(':') ? raw.split(':')[0].padStart(2, '0') : '09';
	});

	let currentMinute = $derived.by(() => {
		const raw = field.type === 'timepicker' ? String(data ?? '') : _time;
		return raw.includes(':') ? raw.split(':')[1].slice(0, 2).padStart(2, '0') : '00';
	});

	function setTimeParts(h: string, m: string) {
		const next = `${h}:${m}`;
		if (field.type === 'timepicker') {
			data = next;
		} else {
			_time = next;
			if (field.type === 'datetimepicker' && selectedSingleDate) {
				data = `${selectedSingleDate}T${next}`;
			}
		}
	}

	let hasValue = $derived(
		field.type === 'daterange' ? Boolean(_start || _end || _toNow) : Boolean(data)
	);
</script>

<BaseField {field}>
	{#snippet children({ id })}
		{#if field.type === 'timepicker'}
			<div class="flex items-center gap-2">
				<button
					{...timePopover.trigger}
					{id}
					type="button"
					class="flex h-9 flex-1 cursor-pointer items-center justify-between gap-2 rounded-lg border bg-[var(--surface)] px-3 text-left text-sm transition-colors {timePopover.open
						? 'border-[var(--brand)] ring-2 ring-[var(--brand)]/20'
						: 'border-[var(--border)] hover:border-[var(--border-strong)]'}"
				>
					<span class="flex items-center gap-2">
						<Icon name="info" size={14} class="text-[var(--text-muted)]" />
						<span class="font-mono text-sm {hasValue ? 'text-[var(--text-primary)]' : 'text-[var(--text-muted)]'}">
							{hasValue ? `${currentHour}:${currentMinute}` : (field.placeholder || 'Select time…')}
						</span>
					</span>
					<Icon
						name="chevron-down"
						size={14}
						class="text-[var(--text-muted)] transition-transform duration-150 {timePopover.open
							? 'rotate-180'
							: ''}"
					/>
				</button>

				{#if hasValue}
					<button
						type="button"
						onclick={clearValue}
						aria-label="Clear time"
						title="Clear"
						class="flex h-9 w-9 shrink-0 cursor-pointer items-center justify-center rounded-lg border border-[var(--border)] bg-[var(--surface)] text-[var(--text-muted)] transition-colors hover:border-[var(--danger)]/40 hover:bg-[var(--danger-bg)] hover:text-[var(--danger)]"
					>
						<Icon name="x" size={14} />
					</button>
				{/if}
			</div>

			{#if timePopover.open}
				<div
					{...timePopover.content}
					in:fly={{ y: -4, duration: MOTION.fast, easing: MOTION.easeOut }}
					out:fade={{ duration: 100 }}
					class="z-50 w-56 overflow-hidden rounded-xl border border-[var(--border)] bg-[var(--surface)] p-2.5 shadow-xl"
				>
					<div class="mb-2 grid grid-cols-2 gap-2 text-center">
						<span class="section-title">Hour</span>
						<span class="section-title">Min</span>
					</div>
					<div class="grid grid-cols-2 gap-2">
						<div class="flex max-h-48 flex-col gap-0.5 overflow-y-auto rounded-lg border border-[var(--border)] bg-[var(--surface-alt)]/50 p-1">
							{#each HOURS as h (h)}
								<button
									type="button"
									onclick={() => setTimeParts(h, currentMinute)}
									class="cursor-pointer rounded-md py-1 text-center font-mono text-xs transition-colors {currentHour === h
										? 'bg-[var(--brand)] font-semibold text-white'
										: 'text-[var(--text-primary)] hover:bg-[var(--surface-alt)]'}"
								>
									{h}
								</button>
							{/each}
						</div>
						<div class="flex max-h-48 flex-col gap-0.5 overflow-y-auto rounded-lg border border-[var(--border)] bg-[var(--surface-alt)]/50 p-1">
							{#each MINUTES as m (m)}
								<button
									type="button"
									onclick={() => setTimeParts(currentHour, m)}
									class="cursor-pointer rounded-md py-1 text-center font-mono text-xs transition-colors {currentMinute === m
										? 'bg-[var(--brand)] font-semibold text-white'
										: 'text-[var(--text-primary)] hover:bg-[var(--surface-alt)]'}"
								>
									{m}
								</button>
							{/each}
						</div>
					</div>
					<div class="mt-2.5 flex items-center justify-between gap-2 border-t border-[var(--border)] pt-2">
						<button
							type="button"
							onclick={() => {
								setPresetToday();
								timePopover.open = false;
							}}
							class="cursor-pointer rounded-md border border-[var(--border)] bg-[var(--surface-alt)] px-2 py-1 text-[11px] font-medium text-[var(--text-secondary)] transition-colors hover:border-[var(--brand)] hover:text-[var(--brand)]"
						>
							Now
						</button>
						<button
							type="button"
							onclick={() => (timePopover.open = false)}
							class="cursor-pointer rounded-md bg-[var(--brand)] px-2.5 py-1 text-[11px] font-medium text-white transition-colors hover:bg-[var(--brand-hover)]"
						>
							Done
						</button>
					</div>
				</div>
			{/if}
		{:else}
			<div class="flex items-center gap-2">
				<button
					{...popover.trigger}
					{id}
					type="button"
					onclick={(e) => {
						popover.trigger.onclick(e);
						if (popover.open) {
							jumpToDate(field.type === 'daterange' ? _start : selectedSingleDate);
						}
					}}
					class="flex h-9 flex-1 cursor-pointer items-center justify-between gap-2 rounded-lg border bg-[var(--surface)] px-3 text-left text-sm transition-colors {popover.open
						? 'border-[var(--brand)] ring-2 ring-[var(--brand)]/20'
						: 'border-[var(--border)] hover:border-[var(--border-strong)]'}"
				>
					<span class="flex min-w-0 items-center gap-2">
						<Icon name="dashboard" size={14} class="text-[var(--text-muted)]" />
						<span class="truncate {hasValue ? 'text-[var(--text-primary)]' : 'text-[var(--text-muted)]'}">
							{triggerLabel}
						</span>
					</span>
					<div class="flex shrink-0 items-center gap-1.5">
						{#if _toNow}
							<Badge variant="success">Live</Badge>
						{/if}
						{#if rangeDays !== null}
							<Badge variant="brand">{rangeDays}d</Badge>
						{/if}
						<Icon
							name="chevron-down"
							size={14}
							class="text-[var(--text-muted)] transition-transform duration-150 {popover.open
								? 'rotate-180'
								: ''}"
						/>
					</div>
				</button>

				{#if hasValue}
					<button
						type="button"
						onclick={clearValue}
						aria-label="Clear date"
						title="Clear"
						class="flex h-9 w-9 shrink-0 cursor-pointer items-center justify-center rounded-lg border border-[var(--border)] bg-[var(--surface)] text-[var(--text-muted)] transition-colors hover:border-[var(--danger)]/40 hover:bg-[var(--danger-bg)] hover:text-[var(--danger)]"
					>
						<Icon name="x" size={14} />
					</button>
				{/if}
			</div>

			{#if popover.open}
				<div
					{...popover.content}
					in:fly={{ y: -4, duration: MOTION.fast, easing: MOTION.easeOut }}
					out:fade={{ duration: 100 }}
					class="z-50 w-[300px] overflow-hidden rounded-xl border border-[var(--border)] bg-[var(--surface)] p-3 shadow-xl"
				>
					<!-- Month navigation -->
					<div class="mb-3 flex items-center justify-between">
						<button
							type="button"
							onclick={prevMonth}
							aria-label="Previous month"
							class="flex h-7 w-7 cursor-pointer items-center justify-center rounded-md text-[var(--text-secondary)] transition-colors hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)]"
						>
							<Icon name="chevron-left" size={15} />
						</button>
						<span class="text-sm font-semibold text-[var(--text-primary)]">
							{MONTHS[viewMonth]} {viewYear}
						</span>
						<button
							type="button"
							onclick={nextMonth}
							aria-label="Next month"
							class="flex h-7 w-7 cursor-pointer items-center justify-center rounded-md text-[var(--text-secondary)] transition-colors hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)]"
						>
							<Icon name="chevron-right" size={15} />
						</button>
					</div>

					<!-- Weekday headers -->
					<div class="mb-1 grid grid-cols-7 text-center">
						{#each WEEKDAYS as wd}
							<span class="py-1 text-[11px] font-medium text-[var(--text-muted)]">{wd}</span>
						{/each}
					</div>

					<!-- Day grid -->
					<div
						class="grid grid-cols-7 gap-y-0.5 text-center"
						role="grid"
						onmouseleave={() => (hoveredDate = '')}
					>
						{#each calendarDays as cell (cell.date)}
							{@const isSelected =
								field.type === 'daterange'
									? isRangeEdge(cell.date)
									: cell.date === selectedSingleDate}
							{@const inRange = isInRange(cell.date)}
							{@const isToday = cell.date === todayStr}
							<button
								type="button"
								onclick={() => handleDayClick(cell.date)}
								onmouseenter={() => (hoveredDate = cell.date)}
								class="flex h-8 w-full cursor-pointer items-center justify-center text-xs transition-colors {isSelected
									? 'rounded-lg bg-[var(--brand)] font-semibold text-white'
									: inRange
										? 'bg-[var(--brand-light)] font-medium text-[var(--brand)]'
										: cell.outside
											? 'rounded-lg text-[var(--text-muted)] opacity-45 hover:bg-[var(--surface-alt)]'
											: isToday
												? 'rounded-lg border border-[var(--brand)]/50 font-semibold text-[var(--brand)] hover:bg-[var(--brand-light)]'
												: 'rounded-lg text-[var(--text-primary)] hover:bg-[var(--surface-alt)]'}"
							>
								{cell.day}
							</button>
						{/each}
					</div>

					<!-- Time picker inside datetimepicker popover -->
					{#if field.type === 'datetimepicker'}
						<div class="mt-3 flex items-center justify-between gap-2 border-t border-[var(--border)] pt-3">
							<span class="text-xs font-medium text-[var(--text-secondary)]">Time</span>
							<input
								type="time"
								value={_time}
								oninput={handleTimeChange}
								class="time-input h-8 rounded-md border border-[var(--border)] bg-[var(--surface-alt)] px-2 text-xs text-[var(--text-primary)] focus:border-[var(--brand)] focus:outline-none"
							/>
						</div>
					{/if}

					<!-- Dynamic "To Now" toggle for daterange -->
					{#if field.type === 'daterange'}
						<div class="mt-3 flex items-center justify-between gap-2 border-t border-[var(--border)] pt-2.5">
							<div>
								<p class="text-xs font-medium text-[var(--text-primary)]">Ongoing (to Now)</p>
								<p class="text-[10px] text-[var(--text-muted)]">End date stays dynamic at today</p>
							</div>
							<button
								{...toNowToggle.trigger}
								type="button"
								aria-label="Toggle ongoing date range to now"
								class="relative inline-flex h-5 w-9 shrink-0 cursor-pointer items-center rounded-full transition-colors {toNowToggle.value
									? 'bg-[var(--brand)]'
									: 'bg-[var(--border-strong)]'}"
							>
								<span
									class="inline-block h-4 w-4 rounded-full bg-white shadow-sm transition-transform {toNowToggle.value
										? 'translate-x-4.5'
										: 'translate-x-0.5'}"
								></span>
							</button>
						</div>
					{/if}

					<!-- Quick presets footer -->
					<div class="mt-3 flex flex-wrap items-center gap-1.5 border-t border-[var(--border)] pt-2.5">
						<button
							type="button"
							onclick={setPresetToday}
							class="cursor-pointer rounded-md border border-[var(--border)] bg-[var(--surface-alt)] px-2 py-1 text-[11px] font-medium text-[var(--text-secondary)] transition-colors hover:border-[var(--brand)] hover:text-[var(--brand)]"
						>
							{field.type === 'datetimepicker' ? 'Now' : 'Today'}
						</button>
						{#if field.type === 'daterange'}
							<button
								type="button"
								onclick={() => setRangePreset('7d')}
								class="cursor-pointer rounded-md border border-[var(--border)] bg-[var(--surface-alt)] px-2 py-1 text-[11px] font-medium text-[var(--text-secondary)] transition-colors hover:border-[var(--brand)] hover:text-[var(--brand)]"
							>
								Last 7d
							</button>
							<button
								type="button"
								onclick={() => setRangePreset('month')}
								class="cursor-pointer rounded-md border border-[var(--border)] bg-[var(--surface-alt)] px-2 py-1 text-[11px] font-medium text-[var(--text-secondary)] transition-colors hover:border-[var(--brand)] hover:text-[var(--brand)]"
							>
								This month
							</button>
						{/if}
						{#if field.type === 'datetimepicker'}
							<button
								type="button"
								onclick={() => (popover.open = false)}
								class="ml-auto cursor-pointer rounded-md bg-[var(--brand)] px-2.5 py-1 text-[11px] font-medium text-white transition-colors hover:bg-[var(--brand-hover)]"
							>
								Done
							</button>
						{/if}
					</div>
				</div>
			{/if}
		{/if}
	{/snippet}
</BaseField>

<style>
	.time-input {
		color-scheme: light;
	}
	:global(.dark) .time-input {
		color-scheme: dark;
	}
</style>
