<script lang="ts">
	import DataValue from '#lib/components/DataValue.svelte';

	type RecordData = Record<string, unknown>;

	let { data }: { data: RecordData[] } = $props();

	let columns = $derived([...new Set(data.flatMap((row) => Object.keys(row)))]);

	function formatHeader(key: string) {
		return key.replace(/([a-z])([A-Z])/g, '$1 $2').replace(/^./, (char) => char.toUpperCase());
	}
</script>

{#if data.length}
	<div class="table-wrapper">
		<table>
			<thead>
				<tr>
					{#each columns as column}
						<th>{formatHeader(column)}</th>
					{/each}
				</tr>
			</thead>
			<tbody>
				{#each data as row, i (i)}
					<tr>
						{#each columns as column}
							<td>
								<DataValue value={row[column]} />
							</td>
						{/each}
					</tr>
				{/each}
			</tbody>
		</table>
	</div>
{:else}
	<p>No data available.</p>
{/if}

<style>
	.table-wrapper {
		width: 100%;
		max-height: 400px;
		overflow: auto;
	}

	table {
		width: 100%;
		border-collapse: collapse;
		text-align: left;
	}

	th,
	td {
		padding: 0.75rem 1rem;
		border: 1px solid var(--border, #ddd);
		vertical-align: top;
	}

	/* Keep headers visible while scrolling */
	thead {
		position: sticky;
		top: 0;
		z-index: 1;
		background: var(--muted, #f5f5f5);
	}

	th {
		background: var(--muted, #f5f5f5);
	}
</style>
