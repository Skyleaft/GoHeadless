<script lang="ts">
	import { Dialog } from 'melt/builders';
	import type { Snippet } from 'svelte';
	import Icon from './Icon.svelte';

	interface Props {
		open?: boolean;
		title?: string;
		size?: 'sm' | 'md' | 'lg' | 'xl';
		onclose?: () => void;
		children: Snippet;
		footer?: Snippet;
	}

	let { open = $bindable(false), title, size = 'md', onclose, children, footer }: Props = $props();

	const sizes = {
		sm: 'max-w-sm',
		md: 'max-w-lg',
		lg: 'max-w-2xl',
		xl: 'max-w-4xl'
	};

	// Track visual open state separately so `[data-open]` triggers enter/exit CSS transitions
	let visualOpen = $state(false);
	let closeTimer: ReturnType<typeof setTimeout> | undefined;

	const dialog = new Dialog({
		open: () => open,
		onOpenChange: (next) => {
			if (open !== next) {
				open = next;
				if (!next) onclose?.();
			}
		},
		closeOnEscape: true,
		closeOnOutsideClick: true,
		scrollLock: true
	});

	// Sync controlled `open` prop with native <dialog> + Melt overlay popover + CSS transitions
	$effect(() => {
		const el = dialog.refs.get('content');
		const overlay = dialog.refs.get('overlay');
		if (!(el instanceof HTMLDialogElement)) return;

		clearTimeout(closeTimer);

		if (open) {
			if (overlay && !overlay.matches(':popover-open')) {
				try {
					overlay.showPopover();
				} catch {
					// ignore if already open
				}
			}
			if (!el.open) {
				el.showModal();
			}
			// Trigger CSS transition on next frame after top-layer promotion
			requestAnimationFrame(() => {
				visualOpen = true;
			});
		} else {
			visualOpen = false;
			if (!el.open) {
				if (overlay && overlay.matches(':popover-open')) {
					try {
						overlay.hidePopover();
					} catch {
						// ignore
					}
				}
				return;
			}
			// Wait for exit transition (fallback timeout for reduced motion)
			const duration = parseFloat(getComputedStyle(el).transitionDuration) * 1000 || 0;
			closeTimer = setTimeout(() => {
				if (!open) {
					if (el.open) el.close();
					if (overlay && overlay.matches(':popover-open')) {
						try {
							overlay.hidePopover();
						} catch {
							// ignore
						}
					}
				}
			}, duration + 20);
		}
	});

	function handleClose() {
		dialog.open = false;
	}
</script>

<div
	{...dialog.overlay}
	data-open={visualOpen ? '' : undefined}
	class="modal-overlay"
></div>

<dialog
	{...dialog.content}
	data-open={visualOpen ? '' : undefined}
	class="modal-dialog m-auto w-[calc(100%-2rem)] {sizes[size]} rounded-xl border border-[var(--border)] bg-[var(--surface)] p-0 text-[var(--text-primary)] shadow-xl"
>
	{#if title}
		<div class="sticky top-0 z-10 flex items-center justify-between border-b border-[var(--border)] bg-[var(--surface)] px-4 py-3.5 sm:px-5 sm:py-4">
			<h3 class="truncate pr-2 text-base font-semibold text-[var(--text-primary)]">{title}</h3>
			<button
				type="button"
				onclick={handleClose}
				class="flex h-8 w-8 shrink-0 cursor-pointer items-center justify-center rounded-lg text-[var(--text-muted)] transition-colors hover:bg-[var(--surface-alt)] hover:text-[var(--text-primary)]"
				aria-label="Close modal"
			>
				<Icon name="x" size={16} />
			</button>
		</div>
	{/if}

	<div class="p-4 sm:p-5">
		{@render children()}
	</div>

	{#if footer}
		<div
			class="sticky bottom-0 z-10 flex flex-wrap items-center justify-end gap-2 rounded-b-xl border-t border-[var(--border)] bg-[var(--surface-alt)] px-4 py-3 sm:px-5 sm:py-3.5"
		>
			{@render footer()}
		</div>
	{/if}
</dialog>

<style>
	.modal-overlay {
		position: fixed;
		inset: 0;
		width: 100vw;
		height: 100vh;
		margin: 0;
		padding: 0;
		border: 0;
		background: rgba(15, 23, 42, 0.55);
		backdrop-filter: blur(4px);
		opacity: 0;
		pointer-events: none;
		transition: opacity 200ms cubic-bezier(0.16, 1, 0.3, 1);
	}

	.modal-overlay[data-open] {
		opacity: 1;
	}

	.modal-dialog {
		position: fixed;
		inset: 0;
		max-height: 90vh;
		overflow-y: auto;
		opacity: 0;
		transform: scale(0.95) translateY(8px);
		transition:
			opacity 200ms cubic-bezier(0.16, 1, 0.3, 1),
			transform 200ms cubic-bezier(0.16, 1, 0.3, 1);
	}

	.modal-dialog[data-open] {
		opacity: 1;
		transform: scale(1) translateY(0);
	}

	.modal-dialog::backdrop {
		background: transparent;
	}
</style>
