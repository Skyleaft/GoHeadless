import type { Component } from 'svelte';
import type { Editor } from '../tiptap/index.js';
import Heading1 from '@lucide/svelte/icons/heading-1';
import Heading2 from '@lucide/svelte/icons/heading-2';
import Heading3 from '@lucide/svelte/icons/heading-3';
import Heading4 from '@lucide/svelte/icons/heading-4';
import List from '@lucide/svelte/icons/list';
import ListOrdered from '@lucide/svelte/icons/list-ordered';
import ListChecks from '@lucide/svelte/icons/list-checks';
import Table from '@lucide/svelte/icons/table';
import ImageIcon from '@lucide/svelte/icons/image';

export interface EdraCommand {
	name: string;
	tooltip: string;
	// eslint-disable-next-line @typescript-eslint/no-explicit-any
	icon: Component<any, any, any>;
	onClick: (editor: Editor) => void;
}

export const commands = {
	headings: [
		{
			name: 'heading1',
			tooltip: 'Heading 1',
			icon: Heading1,
			onClick: (editor: Editor) => editor.chain().focus().toggleHeading({ level: 1 }).run()
		},
		{
			name: 'heading2',
			tooltip: 'Heading 2',
			icon: Heading2,
			onClick: (editor: Editor) => editor.chain().focus().toggleHeading({ level: 2 }).run()
		},
		{
			name: 'heading3',
			tooltip: 'Heading 3',
			icon: Heading3,
			onClick: (editor: Editor) => editor.chain().focus().toggleHeading({ level: 3 }).run()
		},
		{
			name: 'heading4',
			tooltip: 'Heading 4',
			icon: Heading4,
			onClick: (editor: Editor) => editor.chain().focus().toggleHeading({ level: 4 }).run()
		}
	] as EdraCommand[],
	lists: [
		{
			name: 'bulletList',
			tooltip: 'Bullet List',
			icon: List,
			onClick: (editor: Editor) => editor.chain().focus().toggleBulletList().run()
		},
		{
			name: 'orderedList',
			tooltip: 'Ordered List',
			icon: ListOrdered,
			onClick: (editor: Editor) => editor.chain().focus().toggleOrderedList().run()
		},
		{
			name: 'taskList',
			tooltip: 'Task List',
			icon: ListChecks,
			onClick: (editor: Editor) => editor.chain().focus().toggleTaskList().run()
		}
	] as EdraCommand[],
	media: [
		{
			name: 'image-placeholder',
			tooltip: 'Image',
			icon: ImageIcon,
			onClick: (editor: Editor) => {
				const url = window.prompt('Enter image URL:');
				if (url) {
					editor.chain().focus().setImage({ src: url }).run();
				}
			}
		}
	] as EdraCommand[],
	table: [
		{
			name: 'table',
			tooltip: 'Table',
			icon: Table,
			onClick: (editor: Editor) =>
				editor.chain().focus().insertTable({ rows: 3, cols: 3, withHeaderRow: true }).run()
		}
	] as EdraCommand[],
	math: [] as EdraCommand[],
	diagram: [] as EdraCommand[]
};
