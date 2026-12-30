import type { Extensions } from '@tiptap/core';
import StarterKit from '@tiptap/starter-kit';
import { CharacterCount, Placeholder } from '@tiptap/extensions';
import Highlight from '@tiptap/extension-highlight';
import { Color, FontSize, TextStyle } from '@tiptap/extension-text-style';
import Typography from '@tiptap/extension-typography';
import Subscript from '@tiptap/extension-subscript';
import Superscript from '@tiptap/extension-superscript';
import TextAlign from '@tiptap/extension-text-align';
import { TaskItem, TaskList } from '@tiptap/extension-list';
import CodeBlockLowlight from '@tiptap/extension-code-block-lowlight';
import Image from '@tiptap/extension-image';
import { common, createLowlight } from 'lowlight';
import {
	Callout,
	ColorHighlighter,
	SelectAcrossAtoms,
	SlashCommand,
	SvelteNodeViewRenderer,
	Table,
	TableCell,
	TableHeader,
	TableRow
} from './tiptap/index.js';
import CodeBlock from './components/CodeBlock.svelte';
import CalloutComp from './components/Callout.svelte';
import SlashCommandComp from './components/SlashCommand.svelte';

const lowlight = createLowlight(common);

export interface EdraExtensionsOptions {
	placeholder?: string;
}

export function getEdraExtensions(options: EdraExtensionsOptions = {}): Extensions {
	return [
		StarterKit.configure({
			orderedList: {
				HTMLAttributes: {
					class: 'list-decimal'
				}
			},
			bulletList: {
				HTMLAttributes: {
					class: 'list-disc'
				}
			},
			heading: {
				levels: [1, 2, 3, 4]
			},
			link: {
				openOnClick: false,
				autolink: true,
				linkOnPaste: true,
				HTMLAttributes: {
					target: '_blank',
					rel: 'noopener noreferrer nofollow'
				}
			},
			codeBlock: false
		}),
		CharacterCount,
		Highlight.configure({
			multicolor: true
		}),
		Placeholder.configure({
			emptyEditorClass: 'is-empty',
			placeholder: ({ node }) => {
				if (node.type.name === 'heading') {
					return `Heading ${node.attrs.level}`;
				}
				return options.placeholder || 'Write something or type "/" for commands…';
			}
		}),
		TextStyle,
		Color,
		FontSize,
		Typography,
		Subscript,
		Superscript,
		TextAlign.configure({
			types: ['heading', 'paragraph']
		}),
		TaskList,
		TaskItem.configure({
			nested: true
		}),
		Table.configure({
			resizable: true
		}),
		TableRow,
		TableHeader,
		TableCell,
		Image.configure({
			allowBase64: true,
			HTMLAttributes: {
				class: 'edra-image'
			}
		}),
		CodeBlockLowlight.configure({
			lowlight
		}).extend({
			addNodeView() {
				return SvelteNodeViewRenderer(CodeBlock);
			}
		}),
		Callout(CalloutComp),
		ColorHighlighter,
		SelectAcrossAtoms,
		SlashCommand(SlashCommandComp)
	];
}
