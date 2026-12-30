<script lang="ts">
	import type { NodeViewProps } from '@tiptap/core';
	import { NodeViewContent, NodeViewWrapper } from '../tiptap/index.js';

	let { node, updateAttributes }: NodeViewProps = $props();

	const emojis = ['💡', 'ℹ️', '⚠️', '✅', '🚨', '📝'];

	function cycleEmoji() {
		const current = node.attrs.emoji || '💡';
		const idx = emojis.indexOf(current);
		updateAttributes({ emoji: emojis[(idx + 1) % emojis.length] });
	}
</script>

<NodeViewWrapper class="edra-callout">
	<button
		type="button"
		class="edra-callout-emoji"
		contenteditable="false"
		onclick={cycleEmoji}
		title="Change callout icon"
		aria-label="Change callout icon"
	>
		{node.attrs.emoji || '💡'}
	</button>
	<div class="edra-callout-body">
		<NodeViewContent />
	</div>
</NodeViewWrapper>
