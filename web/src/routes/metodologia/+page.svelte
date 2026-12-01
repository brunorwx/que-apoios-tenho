<script lang="ts">
	import { i18n } from '#lib/i18n.svelte.ts';
</script>

<svelte:head><title>{i18n.lang === 'en' ? 'How it works and sources' : 'Como funciona e fontes'} — Que apoios tenho?</title></svelte:head>

{#if i18n.lang === 'en'}
	<article class="prose" lang="en">
		<h1>How it works and sources</h1>
		<p>Each support is a rule written as open-source code. Its values (limits, rates, amounts) live in a separate file per year, and each value cites its official source and the date it was verified.</p>
		<h2>Sources</h2>
		<ul>
			<li>Laws, ordinances and orders: Diário da República.</li>
			<li>Taxes (IRS Jovem, IMT, IRS brackets): Portal das Finanças, tax codes.</li>
			<li>Family allowance and Garantia para a Infância: Segurança Social practical guides.</li>
			<li>Porta 65 Jovem, Porta 65+ and the extraordinary rent support: Portal da Habitação (IHRU).</li>
			<li>Social energy tariff: DGEG and ERSE.</li>
			<li>State guarantee for young people's home loans: Decree-Law 44/2024.</li>
		</ul>
		<h2>Estimates</h2>
		<p>Amounts are ranges, not exact figures. When the law uses income from earlier years and you did not provide it, we use your current income as an approximation and mark the result as “probably eligible”. The official decision always belongs to the responsible agency.</p>
		<h2>Known limitations</h2>
		<ul>
			<li>Porta 65 Jovem: we compute the points score, but approval also depends on the yearly budget; location-based increases (historic or interior areas) are not counted.</li>
			<li>IRS Jovem: deductions other than general family expenses and joint filing are not considered, hence a range.</li>
			<li>Not yet included: Creche Feliz, RSI, CSI and other supports.</li>
		</ul>
		<p>We use no official logos and do not speak on behalf of any public body.</p>
	</article>
{:else}
<article class="prose">
	<h1>Como funciona e fontes</h1>
	<p>Cada apoio é uma regra escrita em código aberto, com os valores (limites, taxas, montantes) separados num ficheiro por ano. Cada valor indica a fonte oficial e a data em que foi verificado.</p>
	<h2>Fontes</h2>
	<ul>
		<li>Leis, portarias e despachos: Diário da República.</li>
		<li>Impostos (IRS Jovem, IMT, escalões): Portal das Finanças, Códigos tributários.</li>
		<li>Abono de família e Garantia para a Infância: Guias Práticos da Segurança Social.</li>
		<li>Porta 65 Jovem, Porta 65+ e apoio extraordinário à renda: Portal da Habitação (IHRU).</li>
		<li>Tarifa social de energia: DGEG e ERSE.</li>
		<li>Garantia pública: Decreto-Lei n.º 44/2024.</li>
	</ul>
	<h2>Estimativas</h2>
	<p>Os valores são intervalos, não números exatos. Quando a lei usa rendimentos de anos anteriores e não os indicou, usamos o seu rendimento atual como aproximação e marcamos o resultado como «provavelmente tem direito». A decisão oficial cabe sempre à entidade responsável.</p>
	<h2>Limitações conhecidas</h2>
	<ul>
		<li>Porta 65 Jovem: calculamos a pontuação, mas a aprovação depende também do orçamento anual; acréscimos por localização (zonas históricas ou do interior) não são contados.</li>
		<li>IRS Jovem: além das despesas gerais familiares, não consideramos outras deduções à coleta nem tributação conjunta; por isso mostramos um intervalo.</li>
		<li>Ainda não incluímos a Creche Feliz, o RSI, o CSI e outros apoios.</li>
	</ul>
	<p>Não usamos logótipos oficiais nem falamos em nome de nenhuma entidade pública.</p>
</article>
{/if}
