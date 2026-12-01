<script lang="ts">
	import type { Result } from '#lib/types.ts';
	import { formatDate, formatRange } from '#lib/format.ts';
	import { t } from '#lib/i18n.svelte.ts';
	import Icon from './Icon.svelte';

	let { result }: { result: Result } = $props();

	const agencyLabel: Record<string, string> = {
		AT: 'Finanças (AT)',
		SS: 'Segurança Social',
		IHRU: 'IHRU / Portal da Habitação',
		DGEG: 'DGEG / ERSE',
		BANKS: 'Bancos'
	};
	const visible = 3;
	const isZero = $derived(Number(result.estimate_eur.max) === 0);
</script>

<article class="card" data-status={result.status} aria-labelledby="{result.rule_id}-title">
	<header>
		<div class="title">
			<h3 id="{result.rule_id}-title">{result.name}</h3>
			<p class="meta">
				<span class="badge status">{t(`status.${result.status}`)}</span>
				{#if result.mode === 'automatic'}<span class="badge auto"><Icon name="zap" size={14} />{t('card.automatic')}</span>{/if}
				<span class="agency">{agencyLabel[result.agency] ?? result.agency}</span>
			</p>
		</div>
		{#if !isZero}
			<p class="amount">
				<strong>{formatRange(result.estimate_eur)}</strong>
				<span>{result.period === 'one_off' ? t('card.oneOff') : result.period === 'pregnancy' ? t('card.perPregnancy') : t('card.perYear')}</span>
			</p>
		{/if}
	</header>

	<ul class="reasons">
		{#each result.reasons.slice(0, visible) as r (r.code + r.text)}
			<li>{r.text}</li>
		{/each}
	</ul>
	{#if result.reasons.length > visible}
		<details class="more">
			<summary>{t('card.allReasons', { n: result.reasons.length })}</summary>
			<ul class="reasons">
				{#each result.reasons.slice(visible) as r (r.code + r.text)}
					<li>{r.text}</li>
				{/each}
			</ul>
		</details>
	{/if}

	{#if result.near_miss}
		<p class="callout nearmiss"><Icon name="target" size={18} /><span><strong>{t('card.nearMiss')}</strong> {result.near_miss.text}</span></p>
	{/if}
	{#if result.deadline && result.status !== 'not_eligible'}
		<p class="callout deadline"><Icon name="clock" size={18} /><span><strong>{t('card.deadline')}</strong> {result.deadline}</span></p>
	{/if}

	<footer>
		{#if result.status !== 'not_eligible'}
			<a class="apply" href={result.how_to_apply.url} target="_blank" rel="noopener noreferrer">{result.how_to_apply.label}<span class="sr-only"> {t('card.newWindow')}</span><Icon name="external" size={16} /></a>
		{/if}
		<details class="sources">
			<summary>{t('card.sources')}</summary>
			<ul>
				{#each result.sources as s (s.label)}
					<li>
						{#if s.url.startsWith('https://')}<a href={s.url} target="_blank" rel="noopener noreferrer">{s.label}</a>{:else}{s.label}{/if}
						— {t('card.verifiedOn', { date: formatDate(s.verified_on) })}
					</li>
				{/each}
			</ul>
		</details>
	</footer>
</article>

<style>
	.card {
		position: relative;
		background: var(--surface);
		border: 1px solid var(--border);
		border-radius: var(--radius-lg);
		padding: 1.25rem 1.4rem 1.1rem;
		margin: 0 0 1rem;
		box-shadow: var(--shadow-sm);
		break-inside: avoid;
		overflow: hidden;
		transition:
			box-shadow 0.2s,
			transform 0.2s var(--ease);
	}
	.card:hover {
		box-shadow: var(--shadow);
	}
	.card::before {
		content: '';
		position: absolute;
		inset: 0 auto 0 0;
		width: 5px;
		background: var(--status-color, var(--border-strong));
	}
	.card[data-status='eligible'] {
		--status-color: var(--ok);
		--status-soft: var(--ok-soft);
	}
	.card[data-status='likely'] {
		--status-color: var(--likely);
		--status-soft: var(--likely-soft);
	}
	.card[data-status='need_more_info'] {
		--status-color: var(--warn);
		--status-soft: var(--warn-soft);
	}
	header {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: flex-start;
		gap: 0.5rem 1.5rem;
	}
	.title {
		flex: 1 1 18rem;
		min-width: 0;
	}
	h3 {
		margin: 0 0 0.45rem;
		font-size: 1.2rem;
	}
	.meta {
		display: flex;
		flex-wrap: wrap;
		gap: 0.4rem 0.6rem;
		align-items: center;
		margin: 0;
		color: var(--muted);
		font-size: 0.88rem;
	}
	.badge {
		display: inline-flex;
		align-items: center;
		gap: 0.3rem;
		border-radius: 999px;
		padding: 0.15rem 0.65rem;
		font-weight: 650;
		font-size: 0.82rem;
		background: var(--surface-2);
		color: var(--text);
	}
	.badge.status {
		background: var(--status-soft, var(--surface-2));
		color: var(--status-color, var(--muted));
	}
	.badge.status::before {
		content: '';
		width: 0.45rem;
		height: 0.45rem;
		border-radius: 50%;
		background: currentColor;
	}
	.badge.auto {
		background: var(--accent-soft);
		color: var(--accent-text);
	}
	.amount {
		margin: 0;
		text-align: right;
		display: grid;
		justify-items: end;
	}
	.amount strong {
		font-size: 1.55rem;
		letter-spacing: -0.025em;
		line-height: 1.15;
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.amount span {
		font-size: 0.88rem;
		color: var(--muted);
	}
	@media (max-width: 30rem) {
		.amount {
			text-align: left;
			justify-items: start;
		}
	}
	.reasons {
		margin: 0.9rem 0 0.4rem;
		padding-left: 1.15rem;
	}
	.reasons li {
		margin: 0.3rem 0;
	}
	.reasons li::marker {
		color: var(--status-color, var(--muted));
	}
	.more summary {
		font-size: 0.95rem;
	}
	.callout {
		display: flex;
		gap: 0.6rem;
		align-items: flex-start;
		padding: 0.65rem 0.85rem;
		border-radius: var(--radius-sm);
		margin: 0.6rem 0;
		font-size: 0.97rem;
	}
	.callout :global(.icon) {
		margin-top: 0.15rem;
	}
	.nearmiss {
		background: var(--warn-soft);
	}
	.nearmiss :global(.icon) {
		color: var(--warn);
	}
	.deadline {
		background: var(--surface-2);
	}
	.deadline :global(.icon) {
		color: var(--muted);
	}
	footer {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem 1rem;
		margin-top: 0.9rem;
		padding-top: 0.9rem;
		border-top: 1px solid var(--border);
	}
	.apply {
		display: inline-flex;
		align-items: center;
		gap: 0.45rem;
		padding: 0.55rem 1.1rem;
		border-radius: 999px;
		background: var(--accent);
		color: var(--on-accent);
		font-weight: 620;
		text-decoration: none;
		box-shadow: var(--shadow-sm);
		transition: background 0.15s;
	}
	.apply:hover {
		background: var(--accent-hover);
	}
	.sources {
		font-size: 0.88rem;
		color: var(--muted);
		flex: 1 1 100%;
	}
	footer:has(.apply) .sources {
		flex: 0 1 auto;
	}
	.sources[open] {
		flex-basis: 100%;
	}
	summary {
		cursor: pointer;
		color: var(--accent-text);
		font-weight: 550;
	}
	.sources ul {
		padding-left: 1.1rem;
	}
	@media print {
		.apply {
			background: none;
			color: #000;
			padding: 0;
			box-shadow: none;
		}
	}
</style>
