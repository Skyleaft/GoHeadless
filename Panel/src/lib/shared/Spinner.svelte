<script lang="ts">
	interface Props {
		size?: 'sm' | 'md' | 'lg';
		class?: string;
	}

	let { size = 'md', class: cls = '' }: Props = $props();

	const sizes = {
		sm: 'h-4 w-4 border-2',
		md: 'h-5 w-5 border-2',
		lg: 'h-8 w-8 border-[3px]'
	};
</script>

<span
	class="inline-block animate-spin rounded-full border-[var(--brand)] border-t-transparent {sizes[size]} {cls}"
	role="status"
	aria-label="Loading"
></span>
