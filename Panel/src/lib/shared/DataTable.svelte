<script lang="ts" generics="T extends Record<string, any>">
	import {
		createTable,
		createSnippetRender,
		Render,
		type Column
	} from '@humanspeak/svelte-headless-table';
	import type { Snippet } from 'svelte';

	export interface DataTableColumn<Row> {
		id: string;
		header: string;
		accessor: (row: Row) => unknown;
		align?: 'left' | 'center' | 'right';
		class?: string;
	}

	interface Props {
		data: T[];
		columns: DataTableColumn<T>[];
		rowId?: (row: T, index: number) => string;
		footer?: Snippet;
		class?: string;
	}

	let { data, columns, rowId, footer, class: cls = '' }: Props = $props();

	const table = createTable<T>(() => data);

	let tableColumns = $derived<Column<T, any>[]>(
		columns.map((col) =>
			table.column({
				id: col.id,
				header: col.header,
				accessor: col.accessor,
				cell: ({ value }) => createSnippetRender(textCell, value)
			})
		)
	);

	let vm = $derived(
		table.createViewModel(tableColumns, {
			rowDataId: rowId,
			reuseKey: columns.map((c) => c.id).join(',')
		})
	);

	function alignClass(align?: 'left' | 'center' | 'right') {
		if (align === 'right') return 'text-right';
		if (align === 'center') return 'text-center';
		return 'text-left';
	}
</script>

{#snippet textCell(val: unknown)}
	{#if val === null || val === undefined || val === ''}
		<span class="text-[var(--text-muted)]">—</span>
	{:else}
		<span>{String(val)}</span>
	{/if}
{/snippet}

<div class="card overflow-hidden {cls}">
	<div class="overflow-x-auto">
		<table {...vm.current.tableAttrs} class="w-full border-collapse text-sm">
			<thead {...vm.current.tableHeadAttrs}>
				{#each vm.current.headerRows as headerRow (headerRow.id)}
					<tr class="border-b border-[var(--border)] bg-[var(--surface-alt)]">
						{#each headerRow.cells as cell, i (cell.id)}
							<th
								class="px-4 py-3 text-[11px] font-semibold tracking-wider text-[var(--text-muted)] uppercase whitespace-nowrap {alignClass(
									columns[i]?.align
								)}"
							>
								<Render of={cell.render()} />
							</th>
						{/each}
					</tr>
				{/each}
			</thead>
			<tbody {...vm.current.tableBodyAttrs}>
				{#each vm.current.pageRows as row (row.id)}
					<tr
						class="border-b border-[var(--border)] transition-colors last:border-0 hover:bg-[var(--surface-alt)]"
					>
						{#each row.cells as cell, i (cell.id)}
							<td
								class="px-4 py-3 text-[var(--text-primary)] {alignClass(columns[i]?.align)} {columns[i]
									?.class ?? ''}"
							>
								<Render of={cell.render()} />
							</td>
						{/each}
					</tr>
				{/each}
			</tbody>
		</table>
	</div>

	{#if footer}
		<div class="border-t border-[var(--border)] bg-[var(--surface-alt)] px-4 py-2.5 text-xs text-[var(--text-muted)]">
			{@render footer()}
		</div>
	{/if}
</div>
