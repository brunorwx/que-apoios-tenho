<script lang="ts">
	import type { EngineResponse, Result } from '#lib/types.ts';
	import { formatDate, formatRange } from '#lib/format.ts';
	import ResultCard from './ResultCard.svelte';
	import Icon, { type IconName } from './Icon.svelte';
	const groupIcon: Record<string, IconName> = { automatico: 'zap', pedir: 'filePlus', quase: 'target', 'mais-info': 'help' };
	import { t } from '#lib/i18n.svelte.ts';

	let { response, onedit }: { response: EngineResponse; onedit: () => void } = $props();

	const positive = (r: Result) => r.status === 'eligible' || r.status === 'likely';
	const groups = $derived([
		{
			id: 'automatico',
			items: response.results.filter((r) => positive(r) && r.mode === 'automatic')
		},
		{
			id: 'pedir',
			items: response.results.filter((r) => positive(r) && r.mode !== 'automatic')
		},
		{
			id: 'quase',
			items: response.results.filter((r) => r.status === 'not_eligible' && r.near_miss)
		},
		{
			id: 'mais-info',
			items: response.results.filter((r) => r.status === 'need_more_info')
		}
	] as const);
	const notApplicable = $derived(response.results.filter((r) => r.status === 'not_eligible' && !r.near_miss));
	const hasOneOff = $derived(Number(response.total_one_off_eur.max) > 0);
	const positiveCount = $derived(groups[0].items.length + groups[1].items.length);

	let heading: HTMLHeadingElement;
	$effect(() => heading?.focus());
</script>

<section aria-labelledby="results-title" class="results rise">
	<h2 id="results-title" tabindex="-1" bind:this={heading}>{t('results.title', { year: response.year })}</h2>

	<div class="totals" role="group" aria-label={t('results.totals')}>
		<div class="total-main">
			<span class="total-label">{t('results.totalAnnual')}</span>
			<strong class="total-value">{formatRange(response.total_annual_eur)}</strong>
			<span class="total-sub">{positiveCount === 1 ? t('results.countOne') : t('results.count', { n: positiveCount })}</span>
		</div>
		{#if hasOneOff}
			<div class="total-oneoff">
				<span class="total-label">{t('results.totalOneOff')}</span>
				<strong>{formatRange(response.total_one_off_eur)}</strong>
			</div>
		{/if}
		<div class="notes">
			{#each response.total_notes ?? [] as note (note)}<p>{note}</p>{/each}
			<p>{response.disclaimer}</p>
		</div>
	</div>

	<div class="actions no-print">
		<button type="button" class="secondary" onclick={onedit}><Icon name="edit" size={18} />{t('results.edit')}</button>
		<button type="button" class="secondary" onclick={() => window.print()}><Icon name="printer" size={18} />{t('results.print')}</button>
	</div>

	{#each groups as g (g.id)}
		{#if g.items.length}
			<section class="group" data-group={g.id} aria-labelledby="g-{g.id}">
				<div class="group-head">
					<span class="group-icon"><Icon name={groupIcon[g.id]} size={22} /></span>
					<div>
						<h2 id="g-{g.id}">{t(`group.${g.id}`)} <span class="count">({g.items.length})</span></h2>
						<p class="hint">{t(`group.${g.id}.hint`)}</p>
					</div>
				</div>
				{#each g.items as r (r.rule_id)}
					<ResultCard result={r} />
				{/each}
			</section>
		{/if}
	{/each}

	{#if notApplicable.length}
		<details class="na">
			<summary><h2>{t('group.na')} <span class="count">({notApplicable.length})</span></h2><Icon name="chevronDown" /></summary>
			{#each notApplicable as r (r.rule_id)}
				<ResultCard result={r} />
			{/each}
		</details>
	{/if}

	<p class="verified"><Icon name="shield" size={16} /> {t('results.verified', { date: formatDate(response.rules_last_verified) })}</p>
</section>

<style>
	.results {
		max-width: 52rem;
		margin: 0 auto;
	}
	#results-title {
		font-size: clamp(1.8rem, 4.5vw, 2.6rem);
		margin: 0.5rem 0 1rem;
	}
	.totals {
		position: relative;
		overflow: hidden;
		display: grid;
		gap: 1rem 2rem;
		background:
			radial-gradient(22rem 14rem at 100% 0%, rgb(242 181 58 / 22%), transparent 70%),
			linear-gradient(135deg, var(--hero-1), var(--hero-2));
		color: #fff;
		border-radius: var(--radius-lg);
		padding: clamp(1.25rem, 4vw, 2rem);
		margin: 0 0 1.25rem;
		box-shadow: var(--shadow-lg);
	}
	@media (min-width: 40rem) {
		.totals {
			grid-template-columns: 1fr auto;
		}
		.notes {
			grid-column: 1 / -1;
		}
	}
	.total-main,
	.total-oneoff {
		display: grid;
		gap: 0.2rem;
		align-content: start;
	}
	.total-label {
		font-size: 0.85rem;
		text-transform: uppercase;
		letter-spacing: 0.08em;
		font-weight: 600;
		opacity: 0.9;
	}
	.total-value {
		font-size: clamp(2.1rem, 6vw, 3.2rem);
		letter-spacing: -0.035em;
		line-height: 1.05;
		font-variant-numeric: tabular-nums;
	}
	.total-sub {
		opacity: 0.92;
	}
	.total-oneoff {
		padding: 0.9rem 1.1rem;
		border-radius: var(--radius);
		background: rgb(255 255 255 / 12%);
		border: 1px solid rgb(255 255 255 / 18%);
	}
	.total-oneoff strong {
		font-size: 1.5rem;
		letter-spacing: -0.02em;
		font-variant-numeric: tabular-nums;
	}
	.notes {
		border-top: 1px solid rgb(255 255 255 / 22%);
		padding-top: 0.75rem;
		font-size: 0.88rem;
	}
	.notes p {
		margin: 0.2rem 0;
		opacity: 0.95;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
		margin-bottom: 0.5rem;
	}
	.group {
		margin-top: 2.25rem;
	}
	.group-head {
		display: flex;
		gap: 0.85rem;
		align-items: flex-start;
		margin-bottom: 0.9rem;
	}
	.group-head h2 {
		margin: 0.1rem 0 0.15rem;
	}
	.group-icon {
		display: grid;
		place-items: center;
		flex: none;
		width: 2.75rem;
		height: 2.75rem;
		border-radius: 14px;
		background: var(--accent-soft);
		color: var(--accent-text);
	}
	.group[data-group='automatico'] .group-icon {
		background: var(--ok-soft);
		color: var(--ok);
	}
	.group[data-group='pedir'] .group-icon {
		background: var(--likely-soft);
		color: var(--likely);
	}
	.group[data-group='quase'] .group-icon,
	.group[data-group='mais-info'] .group-icon {
		background: var(--warn-soft);
		color: var(--warn);
	}
	.hint {
		color: var(--muted);
		margin: 0;
	}
	.count {
		color: var(--muted);
		font-weight: 500;
	}
	.na {
		margin-top: 2.25rem;
		border-top: 1px solid var(--border);
		padding-top: 0.5rem;
	}
	.na summary {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
		cursor: pointer;
		list-style: none;
		padding: 0.5rem 0;
		color: var(--muted);
	}
	.na summary::-webkit-details-marker {
		display: none;
	}
	.na summary h2 {
		margin: 0;
		font-size: 1.2rem;
	}
	.na summary :global(.icon) {
		transition: transform 0.2s var(--ease);
	}
	.na[open] summary :global(.icon) {
		transform: rotate(180deg);
	}
	.verified {
		display: flex;
		align-items: center;
		gap: 0.4rem;
		color: var(--muted);
		font-size: 0.9rem;
		margin-top: 2rem;
	}
	h2:focus {
		outline: none;
	}
	@media print {
		.na {
			display: block;
		}
		.totals {
			background: #fff;
			color: #000;
			border: 2px solid #000;
			box-shadow: none;
		}
	}
</style>
