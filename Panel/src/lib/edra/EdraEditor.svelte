<script lang="ts">
	import { Tiptap, useEditor } from './tiptap/index.js';
	import { getEdraExtensions } from './extensions.js';
	import Toolbar from './components/Toolbar.svelte';
	import './editor.css';

	interface Props {
		value?: string;
		placeholder?: string;
		editable?: boolean;
		onFileUpload?: (file: File) => Promise<string>;
		onchange?: (html: string) => void;
	}

	let {
		value = $bindable(''),
		placeholder,
		editable = true,
		onFileUpload,
		onchange
	}: Props = $props();

	let lastEmitted = value || '';
	let charCount = $state(0);
	let wordCount = $state(0);

	const editor = useEditor({
		content: value || '',
		editable,
		extensions: getEdraExtensions({ placeholder }),
		onCreate: ({ editor: e }) => {
			charCount = e.storage.characterCount?.characters?.() ?? 0;
			wordCount = e.storage.characterCount?.words?.() ?? 0;
		},
		onUpdate: ({ editor: e }) => {
			const html = e.isEmpty ? '' : e.getHTML();
			lastEmitted = html;
			value = html;
			charCount = e.storage.characterCount?.characters?.() ?? 0;
			wordCount = e.storage.characterCount?.words?.() ?? 0;
			onchange?.(html);
		}
	});

	// Sync external value updates into the editor
	$effect(() => {
		if (!editor) return;
		const next = value || '';
		if (next !== lastEmitted) {
			lastEmitted = next;
			editor.commands.setContent(next, { emitUpdate: false });
			charCount = editor.storage.characterCount?.characters?.() ?? 0;
			wordCount = editor.storage.characterCount?.words?.() ?? 0;
		}
	});

	// Sync editable prop
	$effect(() => {
		if (!editor) return;
		if (editor.isEditable !== editable) {
			editor.setEditable(editable);
		}
	});
</script>

<div class="edra-root">
	{#if editor}
		{#if editable}
			<Toolbar {editor} {onFileUpload} />
		{/if}
		<div class="edra-content-wrap">
			<Tiptap {editor}>
				<Tiptap.Content class="" />
			</Tiptap>
		</div>
		<div class="edra-footer">
			<span>Type <code>/</code> for commands</span>
			<span>{wordCount} words · {charCount} chars</span>
		</div>
	{/if}
</div>
