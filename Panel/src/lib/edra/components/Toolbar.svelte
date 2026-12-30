<script lang="ts">
	import type { Editor } from '../tiptap/index.js';
	import { useEditorState } from '../tiptap/index.js';
	import Undo2 from '@lucide/svelte/icons/undo-2';
	import Redo2 from '@lucide/svelte/icons/redo-2';
	import Bold from '@lucide/svelte/icons/bold';
	import Italic from '@lucide/svelte/icons/italic';
	import Underline from '@lucide/svelte/icons/underline';
	import Strikethrough from '@lucide/svelte/icons/strikethrough';
	import Code from '@lucide/svelte/icons/code';
	import Highlighter from '@lucide/svelte/icons/highlighter';
	import Heading1 from '@lucide/svelte/icons/heading-1';
	import Heading2 from '@lucide/svelte/icons/heading-2';
	import Heading3 from '@lucide/svelte/icons/heading-3';
	import Pilcrow from '@lucide/svelte/icons/pilcrow';
	import List from '@lucide/svelte/icons/list';
	import ListOrdered from '@lucide/svelte/icons/list-ordered';
	import ListChecks from '@lucide/svelte/icons/list-checks';
	import Quote from '@lucide/svelte/icons/quote';
	import SquareCode from '@lucide/svelte/icons/square-code';
	import Minus from '@lucide/svelte/icons/minus';
	import AlignLeft from '@lucide/svelte/icons/align-left';
	import AlignCenter from '@lucide/svelte/icons/align-center';
	import AlignRight from '@lucide/svelte/icons/align-right';
	import Link2 from '@lucide/svelte/icons/link-2';
	import Unlink from '@lucide/svelte/icons/unlink';
	import ImageIcon from '@lucide/svelte/icons/image';
	import TableIcon from '@lucide/svelte/icons/table';
	import Lightbulb from '@lucide/svelte/icons/lightbulb';
	import Subscript from '@lucide/svelte/icons/subscript';
	import Superscript from '@lucide/svelte/icons/superscript';
	import RemoveFormatting from '@lucide/svelte/icons/remove-formatting';

	interface Props {
		editor: Editor;
		onFileUpload?: (file: File) => Promise<string>;
	}

	let { editor, onFileUpload }: Props = $props();

	let fileInput: HTMLInputElement | undefined = $state();
	let uploading = $state(false);
	let showLinkInput = $state(false);
	let linkUrl = $state('');

	const editorState = useEditorState({
		editor,
		selector: ({ editor: e }) => ({
			canUndo: e.can().undo(),
			canRedo: e.can().redo(),
			bold: e.isActive('bold'),
			italic: e.isActive('italic'),
			underline: e.isActive('underline'),
			strike: e.isActive('strike'),
			code: e.isActive('code'),
			highlight: e.isActive('highlight'),
			subscript: e.isActive('subscript'),
			superscript: e.isActive('superscript'),
			paragraph: e.isActive('paragraph'),
			h1: e.isActive('heading', { level: 1 }),
			h2: e.isActive('heading', { level: 2 }),
			h3: e.isActive('heading', { level: 3 }),
			bulletList: e.isActive('bulletList'),
			orderedList: e.isActive('orderedList'),
			taskList: e.isActive('taskList'),
			blockquote: e.isActive('blockquote'),
			codeBlock: e.isActive('codeBlock'),
			alignLeft: e.isActive({ textAlign: 'left' }),
			alignCenter: e.isActive({ textAlign: 'center' }),
			alignRight: e.isActive({ textAlign: 'right' }),
			link: e.isActive('link'),
			table: e.isActive('table')
		})
	});

	function toggleLink() {
		if (showLinkInput) {
			showLinkInput = false;
			return;
		}
		linkUrl = editor.getAttributes('link').href || '';
		showLinkInput = true;
	}

	function applyLink(e: Event) {
		e.preventDefault();
		const trimmed = linkUrl.trim();
		if (!trimmed) {
			editor.chain().focus().unsetLink().run();
		} else {
			const href = /^https?:\/\/|^\/|^mailto:/.test(trimmed) ? trimmed : `https://${trimmed}`;
			editor.chain().focus().extendMarkRange('link').setLink({ href }).run();
		}
		showLinkInput = false;
		linkUrl = '';
	}

	function triggerImagePicker() {
		if (onFileUpload) {
			fileInput?.click();
		} else {
			const url = window.prompt('Enter image URL:');
			if (url) editor.chain().focus().setImage({ src: url }).run();
		}
	}

	async function handleFileChange(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		if (!file || !onFileUpload) return;
		uploading = true;
		try {
			const url = await onFileUpload(file);
			if (url) {
				editor.chain().focus().setImage({ src: url, alt: file.name }).run();
			}
		} catch (err) {
			console.error('Image upload failed:', err);
		} finally {
			uploading = false;
			input.value = '';
		}
	}
</script>

<div class="edra-toolbar" role="toolbar" aria-label="Rich text formatting">
	<!-- History -->
	<div class="edra-toolbar-group">
		<button
			type="button"
			class="edra-tool-btn"
			disabled={!$editorState.canUndo}
			onclick={() => editor.chain().focus().undo().run()}
			title="Undo (Ctrl+Z)"
			aria-label="Undo"
		>
			<Undo2 size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn"
			disabled={!$editorState.canRedo}
			onclick={() => editor.chain().focus().redo().run()}
			title="Redo (Ctrl+Y)"
			aria-label="Redo"
		>
			<Redo2 size={15} />
		</button>
	</div>

	<span class="edra-toolbar-sep" aria-hidden="true"></span>

	<!-- Headings -->
	<div class="edra-toolbar-group">
		<button
			type="button"
			class="edra-tool-btn {$editorState.paragraph ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().setParagraph().run()}
			title="Paragraph"
			aria-label="Paragraph"
		>
			<Pilcrow size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn {$editorState.h1 ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().toggleHeading({ level: 1 }).run()}
			title="Heading 1"
			aria-label="Heading 1"
		>
			<Heading1 size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn {$editorState.h2 ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().toggleHeading({ level: 2 }).run()}
			title="Heading 2"
			aria-label="Heading 2"
		>
			<Heading2 size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn {$editorState.h3 ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().toggleHeading({ level: 3 }).run()}
			title="Heading 3"
			aria-label="Heading 3"
		>
			<Heading3 size={15} />
		</button>
	</div>

	<span class="edra-toolbar-sep" aria-hidden="true"></span>

	<!-- Inline marks -->
	<div class="edra-toolbar-group">
		<button
			type="button"
			class="edra-tool-btn {$editorState.bold ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().toggleBold().run()}
			title="Bold (Ctrl+B)"
			aria-label="Bold"
		>
			<Bold size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn {$editorState.italic ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().toggleItalic().run()}
			title="Italic (Ctrl+I)"
			aria-label="Italic"
		>
			<Italic size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn {$editorState.underline ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().toggleUnderline().run()}
			title="Underline (Ctrl+U)"
			aria-label="Underline"
		>
			<Underline size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn {$editorState.strike ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().toggleStrike().run()}
			title="Strikethrough"
			aria-label="Strikethrough"
		>
			<Strikethrough size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn {$editorState.highlight ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().toggleHighlight().run()}
			title="Highlight"
			aria-label="Highlight"
		>
			<Highlighter size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn {$editorState.code ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().toggleCode().run()}
			title="Inline Code"
			aria-label="Inline Code"
		>
			<Code size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn {$editorState.subscript ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().toggleSubscript().run()}
			title="Subscript"
			aria-label="Subscript"
		>
			<Subscript size={14} />
		</button>
		<button
			type="button"
			class="edra-tool-btn {$editorState.superscript ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().toggleSuperscript().run()}
			title="Superscript"
			aria-label="Superscript"
		>
			<Superscript size={14} />
		</button>
	</div>

	<span class="edra-toolbar-sep" aria-hidden="true"></span>

	<!-- Alignment -->
	<div class="edra-toolbar-group">
		<button
			type="button"
			class="edra-tool-btn {$editorState.alignLeft ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().setTextAlign('left').run()}
			title="Align Left"
			aria-label="Align Left"
		>
			<AlignLeft size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn {$editorState.alignCenter ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().setTextAlign('center').run()}
			title="Align Center"
			aria-label="Align Center"
		>
			<AlignCenter size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn {$editorState.alignRight ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().setTextAlign('right').run()}
			title="Align Right"
			aria-label="Align Right"
		>
			<AlignRight size={15} />
		</button>
	</div>

	<span class="edra-toolbar-sep" aria-hidden="true"></span>

	<!-- Lists & Blocks -->
	<div class="edra-toolbar-group">
		<button
			type="button"
			class="edra-tool-btn {$editorState.bulletList ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().toggleBulletList().run()}
			title="Bullet List"
			aria-label="Bullet List"
		>
			<List size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn {$editorState.orderedList ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().toggleOrderedList().run()}
			title="Ordered List"
			aria-label="Ordered List"
		>
			<ListOrdered size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn {$editorState.taskList ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().toggleTaskList().run()}
			title="Task List"
			aria-label="Task List"
		>
			<ListChecks size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn {$editorState.blockquote ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().toggleBlockquote().run()}
			title="Blockquote"
			aria-label="Blockquote"
		>
			<Quote size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn {$editorState.codeBlock ? 'is-active' : ''}"
			onclick={() => editor.chain().focus().toggleCodeBlock().run()}
			title="Code Block"
			aria-label="Code Block"
		>
			<SquareCode size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn"
			onclick={() => editor.chain().focus().setCallout().run()}
			title="Callout"
			aria-label="Callout"
		>
			<Lightbulb size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn"
			onclick={() => editor.chain().focus().setHorizontalRule().run()}
			title="Horizontal Rule"
			aria-label="Horizontal Rule"
		>
			<Minus size={15} />
		</button>
	</div>

	<span class="edra-toolbar-sep" aria-hidden="true"></span>

	<!-- Insert -->
	<div class="edra-toolbar-group">
		<button
			type="button"
			class="edra-tool-btn {$editorState.link || showLinkInput ? 'is-active' : ''}"
			onclick={toggleLink}
			title="Insert / Edit Link"
			aria-label="Insert Link"
		>
			<Link2 size={15} />
		</button>
		{#if $editorState.link}
			<button
				type="button"
				class="edra-tool-btn"
				onclick={() => editor.chain().focus().unsetLink().run()}
				title="Remove Link"
				aria-label="Remove Link"
			>
				<Unlink size={15} />
			</button>
		{/if}
		<button
			type="button"
			class="edra-tool-btn"
			disabled={uploading}
			onclick={triggerImagePicker}
			title={uploading ? 'Uploading…' : 'Insert Image'}
			aria-label="Insert Image"
		>
			<ImageIcon size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn {$editorState.table ? 'is-active' : ''}"
			onclick={() =>
				editor.chain().focus().insertTable({ rows: 3, cols: 3, withHeaderRow: true }).run()}
			title="Insert Table"
			aria-label="Insert Table"
		>
			<TableIcon size={15} />
		</button>
		<button
			type="button"
			class="edra-tool-btn"
			onclick={() => editor.chain().focus().unsetAllMarks().clearNodes().run()}
			title="Clear Formatting"
			aria-label="Clear Formatting"
		>
			<RemoveFormatting size={15} />
		</button>
	</div>

	{#if onFileUpload}
		<input
			bind:this={fileInput}
			type="file"
			accept="image/*"
			class="sr-only"
			onchange={handleFileChange}
		/>
	{/if}
</div>

{#if showLinkInput}
	<div class="edra-link-bar">
		<input
			type="url"
			bind:value={linkUrl}
			placeholder="https://example.com"
			class="edra-link-input"
			onkeydown={(e) => {
				if (e.key === 'Enter') applyLink(e);
				if (e.key === 'Escape') showLinkInput = false;
			}}
		/>
		<button type="button" class="edra-link-apply" onclick={applyLink}>Apply</button>
		<button type="button" class="edra-link-cancel" onclick={() => (showLinkInput = false)}>
			Cancel
		</button>
	</div>
{/if}
