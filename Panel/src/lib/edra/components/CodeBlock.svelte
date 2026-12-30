<script lang="ts">
	import type { NodeViewProps } from '@tiptap/core';
	import { NodeViewContent, NodeViewWrapper } from '../tiptap/index.js';
	import Check from '@lucide/svelte/icons/check';
	import Copy from '@lucide/svelte/icons/copy';

	let { node, updateAttributes }: NodeViewProps = $props();

	let copied = $state(false);
	const languages = [
		'',
		'javascript',
		'typescript',
		'go',
		'python',
		'json',
		'html',
		'css',
		'bash',
		'sql',
		'yaml',
		'markdown'
	];

	function copyCode() {
		const text = node.textContent;
		navigator.clipboard?.writeText(text).then(() => {
			copied = true;
			setTimeout(() => (copied = false), 1500);
		});
	}
</script>

<NodeViewWrapper class="edra-codeblock">
	<div class="edra-codeblock-header" contenteditable="false">
		<select
			class="edra-codeblock-lang"
			value={node.attrs.language || ''}
			onchange={(e) => updateAttributes({ language: (e.currentTarget as HTMLSelectElement).value })}
			aria-label="Code language"
		>
			<option value="">Plain text</option>
			{#each languages.filter(Boolean) as lang}
				<option value={lang}>{lang}</option>
			{/each}
		</select>
		<button
			type="button"
			class="edra-codeblock-copy"
			onclick={copyCode}
			title="Copy code"
			aria-label="Copy code"
		>
			{#if copied}
				<Check size={13} />
				<span>Copied</span>
			{:else}
				<Copy size={13} />
				<span>Copy</span>
			{/if}
		</button>
	</div>
	<pre><code><NodeViewContent /></code></pre>
</NodeViewWrapper>
