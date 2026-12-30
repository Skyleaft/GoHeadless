<script lang="ts">
	import type { Field } from '$lib/types/collection';
	import BaseField from './BaseField.svelte';
	import { EdraEditor } from '$lib/edra/index.js';
	import { uploadApi } from '$lib/api/upload';
	import { getFileUrl } from '$lib/utils/path';

	interface Props {
		field: Field;
		data: string;
	}

	let { field, data = $bindable('') }: Props = $props();

	async function handleFileUpload(file: File): Promise<string> {
		const res = await uploadApi.upload(file);
		return getFileUrl(res.path);
	}
</script>

<BaseField {field}>
	<EdraEditor
		bind:value={data}
		placeholder={field.placeholder || 'Write something or type "/" for commands…'}
		onFileUpload={handleFileUpload}
	/>
</BaseField>
