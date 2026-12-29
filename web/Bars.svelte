<script lang="ts" module>
	export interface Series {
		name: string;
		values: number[];
		tone?: 'primary' | 'positive' | 'negative' | 'muted';
	}
</script>

<script lang="ts">
	import { text } from './text';

	// One group of bars per label, oldest first, one bar per series; the values are amounts of the same unit.
	let {
		labels,
		series,
		label,
		format = (v: number) => String(v)
	}: { labels: string[]; series: Series[]; label: string; format?: (v: number) => string } = $props();

	let max = $derived(Math.max(0, ...series.flatMap((s) => s.values)));
	let summary = $derived(
		`${label}: ` + labels.map((l, i) => `${l} ${series.map((s) => `${s.name} ${format(s.values[i] ?? 0)}`).join(', ')}`).join('; ')
	);
</script>

<div class="bars-cell">
	{#if series.length > 1}
		<div class="legend" aria-hidden="true">
			{#each series as s (s.name)}<span class="key {s.tone ?? 'primary'}">{s.name}</span>{/each}
		</div>
	{/if}
	<div class="bars" role="img" aria-label={summary}>
		{#each labels as l, i (i)}
			<span class="group" title={`${l}: ${series.map((s) => `${s.name} ${format(s.values[i] ?? 0)}`).join(', ')}`}>
				{#each series as s (s.name)}
					{@const v = s.values[i] ?? 0}
					<span class={['bar', s.tone ?? 'primary', { empty: v <= 0 }]} style:height={max > 0 && v > 0 ? `${Math.max(4, (v / max) * 100)}%` : undefined}></span>
				{/each}
			</span>
		{/each}
	</div>
	<div class="axis" aria-hidden="true">
		<span>{labels[0]}</span>
		<span>{text.highest(format(max))}</span>
		<span>{labels[labels.length - 1]}</span>
	</div>
	<details>
		<summary>{text.details}</summary>
		<ul>
			{#each labels as l, i (i)}
				<li><span>{l}</span><span class="num">{series.map((s) => (series.length > 1 ? `${s.name} ` : '') + format(s.values[i] ?? 0)).join(' · ')}</span></li>
			{/each}
		</ul>
	</details>
</div>

<style>
	.bars-cell {
		padding: var(--space-3) var(--space-4);
	}

	.legend {
		display: flex;
		gap: var(--space-3);
		margin-bottom: var(--space-2);
		color: var(--muted-foreground);
		font-size: var(--text-footnote);
	}

	.key::before {
		content: '';
		display: inline-block;
		width: 8px;
		height: 8px;
		margin-right: var(--space-1);
		border-radius: 2px;
		background: var(--bar-color);
	}

	.bars {
		display: flex;
		align-items: flex-end;
		gap: 4px;
		height: 120px;
		border-bottom: var(--hairline) solid var(--separator);
	}

	.group {
		display: flex;
		flex: 1 1 0;
		align-items: flex-end;
		gap: 1px;
		min-width: 0;
		height: 100%;
	}

	.bar {
		flex: 1 1 0;
		border-radius: 3px 3px 0 0;
		background: var(--bar-color);
	}

	.bar.empty {
		height: 2px;
		border-radius: 0;
		background: var(--fill);
	}

	.primary {
		--bar-color: var(--chart-1);
	}

	.positive {
		--bar-color: var(--positive);
	}

	.negative {
		--bar-color: var(--negative);
	}

	.muted {
		--bar-color: var(--muted-foreground);
	}

	.axis {
		display: flex;
		justify-content: space-between;
		gap: var(--space-2);
		margin-top: var(--space-1);
		color: var(--muted-foreground);
		font-size: var(--text-footnote);
		font-variant-numeric: tabular-nums;
	}

	details {
		color: var(--muted-foreground);
		font-size: var(--text-subhead);
	}

	summary {
		min-height: var(--control-height);
		align-content: center;
		color: var(--tint);
		cursor: pointer;
	}

	details ul {
		margin: var(--space-2) 0 0;
		padding: 0;
		list-style: none;
	}

	details li {
		display: flex;
		justify-content: space-between;
		gap: var(--space-3);
		padding: 2px 0;
	}
</style>
