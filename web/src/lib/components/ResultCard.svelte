<script lang="ts">
	import type { Result } from '#lib/types.ts';
	import { formatDate, formatRange } from '#lib/format.ts';

	let { result }: { result: Result } = $props();

	const statusLabel: Record<Result['status'], string> = {
		eligible: 'Tem direito',
		likely: 'Provavelmente tem direito',
		not_eligible: 'Não tem direito',
		need_more_info: 'Faltam dados'
	};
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
		<h3 id="{result.rule_id}-title">{result.name}</h3>
		<p class="meta">
			<span class="badge">{statusLabel[result.status]}</span>
			<span>{agencyLabel[result.agency] ?? result.agency}</span>
			{#if result.mode === 'automatic'}<span class="badge auto">Automático</span>{/if}
		</p>
	</header>

	{#if !isZero}
		<p class="amount">
			<strong>{formatRange(result.estimate_eur)}</strong>
			<span>{result.period === 'one_off' ? 'uma vez' : 'por ano'}</span>
		</p>
	{/if}

	<ul class="reasons">
		{#each result.reasons.slice(0, visible) as r (r.code + r.text)}
			<li>{r.text}</li>
		{/each}
	</ul>
	{#if result.reasons.length > visible}
		<details>
			<summary>Ver todos os motivos ({result.reasons.length})</summary>
			<ul class="reasons">
				{#each result.reasons.slice(visible) as r (r.code + r.text)}
					<li>{r.text}</li>
				{/each}
			</ul>
		</details>
	{/if}

	{#if result.near_miss}
		<p class="nearmiss"><strong>Quase lá:</strong> {result.near_miss.text}</p>
	{/if}
	{#if result.deadline && result.status !== 'not_eligible'}
		<p class="deadline"><strong>Prazo:</strong> {result.deadline}</p>
	{/if}

	{#if result.status !== 'not_eligible'}
		<p><a class="apply" href={result.how_to_apply.url} target="_blank" rel="noopener noreferrer">{result.how_to_apply.label}<span class="sr-only"> (abre noutra janela)</span></a></p>
	{/if}

	<details class="sources">
		<summary>Fonte legal e data de verificação</summary>
		<ul>
			{#each result.sources as s (s.label)}
				<li>
					{#if s.url.startsWith('https://')}<a href={s.url} target="_blank" rel="noopener noreferrer">{s.label}</a>{:else}{s.label}{/if}
					— verificado em {formatDate(s.verified_on)}
				</li>
			{/each}
		</ul>
	</details>
</article>

<style>
	.card {
		background: var(--surface);
		border: 1px solid var(--border);
		border-left: 6px solid var(--status-color, var(--border));
		border-radius: var(--radius);
		padding: 1rem 1.1rem;
		margin: 0 0 1rem;
		break-inside: avoid;
	}
	.card[data-status='eligible'] {
		--status-color: var(--ok);
	}
	.card[data-status='likely'] {
		--status-color: var(--likely);
	}
	.card[data-status='need_more_info'] {
		--status-color: var(--warn);
	}
	h3 {
		margin: 0 0 0.25rem;
		font-size: 1.1rem;
	}
	.meta {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
		align-items: center;
		margin: 0;
		color: var(--muted);
		font-size: 0.9rem;
	}
	.badge {
		background: var(--surface-2);
		border-radius: 999px;
		padding: 0.1rem 0.6rem;
		color: var(--text);
		font-weight: 600;
	}
	.badge.auto {
		background: var(--accent-soft);
	}
	.amount {
		margin: 0.6rem 0 0.4rem;
		font-size: 1.35rem;
	}
	.amount span {
		font-size: 0.95rem;
		color: var(--muted);
		margin-left: 0.3rem;
	}
	.reasons {
		margin: 0.4rem 0;
		padding-left: 1.2rem;
	}
	.reasons li {
		margin: 0.2rem 0;
	}
	.nearmiss {
		background: var(--warn-soft);
		padding: 0.5rem 0.7rem;
		border-radius: 6px;
	}
	.apply {
		font-weight: 600;
	}
	.sources {
		font-size: 0.88rem;
		color: var(--muted);
	}
	summary {
		cursor: pointer;
		color: var(--accent);
	}
</style>
