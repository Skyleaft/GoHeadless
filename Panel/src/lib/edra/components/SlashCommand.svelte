<script lang="ts">
	import type { EdraCommand } from '../commands/index.js';

	interface SlashGroup {
		name: string;
		title: string;
		commands: EdraCommand[];
	}

	interface Props {
		items: SlashGroup[];
		command: (item: EdraCommand) => void;
	}

	let { items = [], command }: Props = $props();

	let flatItems = $derived(items.flatMap((g) => g.commands.map((cmd) => ({ group: g.name, cmd }))));

	let selectedIndex = $state(0);
	let menuEl: HTMLDivElement | undefined = $state();

	$effect(() => {
		if (selectedIndex >= flatItems.length) {
			selectedIndex = Math.max(0, flatItems.length - 1);
		}
	});

	$effect(() => {
		const el = menuEl?.querySelector<HTMLButtonElement>(`[data-idx="${selectedIndex}"]`);
		el?.scrollIntoView({ block: 'nearest' });
	});

	export function onKeyDown({ event }: { event: KeyboardEvent }): boolean {
		if (flatItems.length === 0) return false;

		if (event.key === 'ArrowUp') {
			selectedIndex = (selectedIndex + flatItems.length - 1) % flatItems.length;
			return true;
		}
		if (event.key === 'ArrowDown') {
			selectedIndex = (selectedIndex + 1) % flatItems.length;
			return true;
		}
		if (event.key === 'Enter') {
			const entry = flatItems[selectedIndex];
			if (entry) {
				command(entry.cmd);
				return true;
			}
		}
		return false;
	}

	function getGlobalIndex(groupIndex: number, cmdIndex: number): number {
		let offset = 0;
		for (let i = 0; i < groupIndex; i++) {
			offset += items[i].commands.length;
		}
		return offset + cmdIndex;
	}
</script>

<div bind:this={menuEl} class="edra-slash-menu" role="listbox" aria-label="Insert block">
	{#if items.length === 0}
		<div class="edra-slash-empty">No matching commands</div>
	{:else}
		{#each items as group, groupIndex (group.name)}
			<div class="edra-slash-group">
				<div class="edra-slash-group-title">{group.title}</div>
				{#each group.commands as cmd, cmdIndex (cmd.name)}
					{@const idx = getGlobalIndex(groupIndex, cmdIndex)}
					{@const IconComp = cmd.icon}
					<button
						type="button"
						role="option"
						data-idx={idx}
						aria-selected={idx === selectedIndex}
						class="edra-slash-item {idx === selectedIndex ? 'is-selected' : ''}"
						onmouseenter={() => (selectedIndex = idx)}
						onclick={() => command(cmd)}
					>
						<span class="edra-slash-icon">
							<IconComp size={15} />
						</span>
						<span class="edra-slash-label">{cmd.tooltip}</span>
					</button>
				{/each}
			</div>
		{/each}
	{/if}
</div>
