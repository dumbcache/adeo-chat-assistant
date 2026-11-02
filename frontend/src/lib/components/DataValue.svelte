<script lang="ts">
	let { value }: { value: unknown } = $props();

	function isObject(value: unknown): value is Record<string, unknown> {
		return typeof value === 'object' && value !== null && !Array.isArray(value);
	}

	function formatKey(key: string) {
		return key.replace(/([a-z])([A-Z])/g, '$1 $2').replace(/^./, (char) => char.toUpperCase());
	}
</script>

{#if value == null || value === ''}
	-
{:else if Array.isArray(value)}
	{#if value.length}
		<div class="nested">
			{#each value as item, i (i)}
				<div class="nested-item">
					<svelte:self value={item} />
				</div>
			{/each}
		</div>
	{:else}
		-
	{/if}
{:else if isObject(value)}
	<table>
		<tbody>
			{#each Object.entries(value) as [key, item] (key)}
				<tr>
					<th>{formatKey(key)}</th>
					<td><svelte:self value={item} /></td>
				</tr>
			{/each}
		</tbody>
	</table>
{:else}
	{String(value)}
{/if}

<style>
	.nested {
		display: grid;
		gap: 0.5rem;
	}

	.nested-item {
		padding: 0.5rem;
		border: 1px solid var(--border, #ddd);
		border-radius: 0.375rem;
	}

	table {
		border-collapse: collapse;
		width: 100%;
	}

	th,
	td {
		padding: 0.4rem 0.6rem;
		border: 1px solid var(--border, #ddd);
		text-align: left;
	}
</style>
