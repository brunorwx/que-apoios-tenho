<script lang="ts">
	import type { EngineResponse, Result } from '#lib/types.ts';
	import { formatDate, formatRange } from '#lib/format.ts';
	import ResultCard from './ResultCard.svelte';

	let { response, onedit }: { response: EngineResponse; onedit: () => void } = $props();

	const positive = (r: Result) => r.status === 'eligible' || r.status === 'likely';
	const groups = $derived([
		{
			id: 'automatico',
			title: 'Já deve estar a receber',
			hint: 'Apoios automáticos. Se tem direito e não os está a receber, siga as indicações em cada cartão.',
			items: response.results.filter((r) => positive(r) && r.mode === 'automatic')
		},
		{
			id: 'pedir',
			title: 'Pode pedir',
			hint: 'Apoios que só recebe se os pedir.',
			items: response.results.filter((r) => positive(r) && r.mode !== 'automatic')
		},
		{
			id: 'quase',
			title: 'Quase lá',
			hint: 'Ficou perto de ter direito: veja o que teria de mudar.',
			items: response.results.filter((r) => r.status === 'not_eligible' && r.near_miss)
		},
		{
			id: 'mais-info',
			title: 'Precisamos de mais informação',
			hint: 'Volte atrás e complete as respostas indicadas.',
			items: response.results.filter((r) => r.status === 'need_more_info')
		}
	]);
	const notApplicable = $derived(response.results.filter((r) => r.status === 'not_eligible' && !r.near_miss));
	const hasOneOff = $derived(Number(response.total_one_off_eur.max) > 0);

	let heading: HTMLHeadingElement;
	$effect(() => heading?.focus());
</script>

<section aria-labelledby="results-title" class="results">
	<h2 id="results-title" tabindex="-1" bind:this={heading}>Os seus resultados para {response.year}</h2>

	<div class="totals" role="group" aria-label="Totais estimados">
		<p>
			<span>Total estimado por ano</span>
			<strong>{formatRange(response.total_annual_eur)}</strong>
		</p>
		{#if hasOneOff}
			<p>
				<span>Poupança única (compra de casa)</span>
				<strong>{formatRange(response.total_one_off_eur)}</strong>
			</p>
		{/if}
		{#each response.total_notes ?? [] as note (note)}<p class="disclaimer">{note}</p>{/each}
		<p class="disclaimer">{response.disclaimer}</p>
	</div>

	<div class="actions no-print">
		<button type="button" class="secondary" onclick={onedit}>Alterar respostas</button>
		<button type="button" class="secondary" onclick={() => window.print()}>Imprimir ou guardar em PDF</button>
	</div>

	{#each groups as g (g.id)}
		{#if g.items.length}
			<section aria-labelledby="g-{g.id}">
				<h2 id="g-{g.id}">{g.title} <span class="count">({g.items.length})</span></h2>
				<p class="hint">{g.hint}</p>
				{#each g.items as r (r.rule_id)}
					<ResultCard result={r} />
				{/each}
			</section>
		{/if}
	{/each}

	{#if notApplicable.length}
		<details class="na">
			<summary><h2>Não se aplica <span class="count">({notApplicable.length})</span></h2></summary>
			{#each notApplicable as r (r.rule_id)}
				<ResultCard result={r} />
			{/each}
		</details>
	{/if}

	<p class="verified">Regras verificadas pela última vez em {formatDate(response.rules_last_verified)}.</p>
</section>

<style>
	.totals {
		background: var(--accent);
		color: var(--on-accent);
		border-radius: var(--radius);
		padding: 1rem 1.2rem;
		margin: 1rem 0;
	}
	.totals p {
		margin: 0.2rem 0;
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: 0.5rem;
		align-items: baseline;
	}
	.totals strong {
		font-size: 1.6rem;
	}
	.totals .disclaimer {
		font-size: 0.88rem;
		opacity: 0.95;
		margin-top: 0.6rem;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
		margin-bottom: 1rem;
	}
	.hint {
		color: var(--muted);
		margin-top: -0.4rem;
	}
	.count {
		color: var(--muted);
		font-weight: 400;
	}
	.na summary h2 {
		display: inline;
	}
	.na summary {
		cursor: pointer;
		margin: 1rem 0;
	}
	.verified {
		color: var(--muted);
		font-size: 0.9rem;
	}
	h2:focus {
		outline: none;
	}
	@media print {
		.na {
			display: block;
		}
	}
</style>
