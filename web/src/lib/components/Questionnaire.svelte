<script lang="ts">
	import { answers, needsIRSJovemStep, setAdultCount } from '#lib/answers.svelte.ts';
	import Term from './Term.svelte';

	let { municipalities, onsubmit }: { municipalities: string[]; onsubmit: () => void } = $props();

	type StepId = 'local' | 'agregado' | 'adultos' | 'rendimentos' | 'irsjovem' | 'habitacao' | 'energia' | 'prestacoes' | 'rever';
	const titles: Record<StepId, string> = {
		local: 'Onde vive',
		agregado: 'Quem vive consigo',
		adultos: 'Idade e IRS',
		rendimentos: 'Rendimentos',
		irsjovem: 'Anos de rendimentos declarados',
		habitacao: 'Habitação',
		energia: 'Eletricidade e gás',
		prestacoes: 'Apoios que já recebe',
		rever: 'Rever respostas'
	};

	const steps = $derived(
		(['local', 'agregado', 'adultos', 'rendimentos', 'irsjovem', 'habitacao', 'energia', 'prestacoes', 'rever'] as StepId[]).filter(
			(s) => s !== 'irsjovem' || needsIRSJovemStep(answers)
		)
	);
	let index = $state(0);
	const current = $derived(steps[Math.min(index, steps.length - 1)]);
	let error = $state('');
	let heading: HTMLHeadingElement | undefined = $state();

	const benefitOptions: { id: string; label: string }[] = [
		{ id: 'abono', label: 'Abono de família' },
		{ id: 'abono_1', label: 'Abono de família — 1.º escalão' },
		{ id: 'rsi', label: 'Rendimento Social de Inserção (RSI)' },
		{ id: 'csi', label: 'Complemento Solidário para Idosos (CSI)' },
		{ id: 'psi', label: 'Prestação Social para a Inclusão (complemento)' },
		{ id: 'desemprego', label: 'Subsídio de desemprego' },
		{ id: 'pensao_social_invalidez', label: 'Pensão social de invalidez' },
		{ id: 'pensao_social_velhice', label: 'Pensão social de velhice' },
		{ id: 'porta65', label: 'Porta 65 Jovem' },
		{ id: 'apoio_renda', label: 'Apoio extraordinário à renda' }
	];
	const kvaOptions = ['1.15', '2.3', '3.45', '4.6', '5.75', '6.9', '10.35', '13.8', '17.25', '20.7'];

	function validate(): string {
		if (current === 'adultos' && answers.adults.some((a) => a.age == null || a.age < 0 || a.age > 120))
			return 'Indique a idade de cada adulto.';
		if (current === 'habitacao' && answers.tenure === 'renting' && (answers.rent == null || answers.rent <= 0))
			return 'Indique o valor da renda mensal.';
		if (current === 'habitacao' && answers.tenure === 'buying' && (answers.price == null || answers.price <= 0))
			return 'Indique o preço da casa.';
		return '';
	}

	function go(delta: number) {
		error = delta > 0 ? validate() : '';
		if (error) return;
		index = Math.max(0, Math.min(steps.length - 1, index + delta));
		queueMicrotask(() => heading?.focus());
	}

	function submit(e: SubmitEvent) {
		e.preventDefault();
		if (current === 'rever') onsubmit();
		else go(1);
	}

	const num = (v: string): number | null => (v.trim() === '' ? null : Number(v.replace(',', '.')));
	const label = (i: number) => (answers.adults.length > 1 ? `Adulto ${i + 1}` : 'Você');
</script>

<form onsubmit={submit} novalidate aria-labelledby="step-title">
	<p class="progress" aria-live="polite">Passo {index + 1} de {steps.length}</p>
	<progress max={steps.length} value={index + 1} aria-hidden="true"></progress>
	<h2 id="step-title" tabindex="-1" bind:this={heading}>{titles[current]}</h2>

	{#if current === 'local'}
		<label for="municipality">Concelho onde vive (ou vai viver)</label>
		<input id="municipality" list="municipalities" autocomplete="off" bind:value={answers.municipality} placeholder="Ex.: Lisboa" />
		<datalist id="municipalities">
			{#each municipalities as m (m)}<option value={m}></option>{/each}
		</datalist>
		<p class="help">Usado para a <Term term="rmr" /> do Porta 65. Pode deixar em branco.</p>
	{:else if current === 'agregado'}
		<fieldset>
			<legend>Quantos adultos fazem parte do <Term term="agregado" />?</legend>
			<div class="choices">
				{#each [1, 2, 3, 4] as n (n)}
					<label class="choice"><input type="radio" name="adults" value={n} checked={answers.adults.length === n} onchange={() => setAdultCount(n)} /> {n}</label>
				{/each}
			</div>
		</fieldset>
		<fieldset>
			<legend>Crianças e jovens a cargo</legend>
			{#each answers.children as c, i (i)}
				<div class="row">
					<label for="child-{i}">Idade da criança {i + 1} (anos)</label>
					<input id="child-{i}" type="number" inputmode="numeric" min="0" max="30" value={c.age ?? ''} oninput={(e) => (c.age = num(e.currentTarget.value))} />
					<button type="button" class="link" onclick={() => answers.children.splice(i, 1)}>Remover<span class="sr-only"> criança {i + 1}</span></button>
					<label class="check wide"><input type="checkbox" bind:checked={c.disability} /> Tem incapacidade igual ou superior a 60 %</label>
				</div>
			{/each}
			<button type="button" class="secondary" onclick={() => answers.children.push({ age: null, disability: false })}>Adicionar criança</button>
		</fieldset>
		{#if answers.adults.length === 1 && answers.children.length > 0}
			<label class="check"><input type="checkbox" bind:checked={answers.singleParent} /> Sou o único adulto responsável pelas crianças (família monoparental)</label>
		{/if}
	{:else if current === 'adultos'}
		{#each answers.adults as a, i (a.id)}
			<fieldset>
				<legend>{label(i)}</legend>
				<label for="age-{i}">Idade a 31 de dezembro de {answers.year}</label>
				<input id="age-{i}" type="number" inputmode="numeric" min="0" max="120" required value={a.age ?? ''} oninput={(e) => (a.age = num(e.currentTarget.value))} />
				<label class="check"><input type="checkbox" bind:checked={a.irsDependent} /> É <Term term="dependente" /> na declaração de IRS dos pais</label>
				<label class="check"><input type="checkbox" bind:checked={a.disability} /> Tem incapacidade igual ou superior a 60 %</label>
			</fieldset>
		{/each}
	{:else if current === 'rendimentos'}
		<p class="help">Valores brutos anuais de {answers.year}, antes de impostos. <Term term="catAB" label="O que são as categorias A e B?" /></p>
		{#each answers.adults as a, i (a.id)}
			<fieldset>
				<legend>{label(i)}</legend>
				<label for="inc-a-{i}">Salário (categoria A), € por ano</label>
				<input id="inc-a-{i}" type="number" inputmode="decimal" min="0" value={a.incomeA ?? ''} oninput={(e) => (a.incomeA = num(e.currentTarget.value))} />
				<label for="inc-b-{i}">Recibos verdes (categoria B), € por ano</label>
				<input id="inc-b-{i}" type="number" inputmode="decimal" min="0" value={a.incomeB ?? ''} oninput={(e) => (a.incomeB = num(e.currentTarget.value))} />
				<label for="inc-p-{i}">Pensões, € por ano</label>
				<input id="inc-p-{i}" type="number" inputmode="decimal" min="0" value={a.incomePension ?? ''} oninput={(e) => (a.incomePension = num(e.currentTarget.value))} />
			</fieldset>
		{/each}
		<label for="prior">Opcional: rendimento bruto total do agregado em {answers.year - 1}, €</label>
		<input id="prior" type="number" inputmode="decimal" min="0" value={answers.priorYearIncome ?? ''} oninput={(e) => (answers.priorYearIncome = num(e.currentTarget.value))} />
		<label class="check"><input type="checkbox" bind:checked={answers.incomeDrop} /> O rendimento do agregado caiu mais de 20 % nos últimos meses</label>
		<p class="help">O abono de família usa o rendimento do ano anterior; se não souber, estimamos com o deste ano.</p>
	{:else if current === 'irsjovem'}
		<p class="help">Para o IRS Jovem conta há quantos anos declara rendimentos de trabalho (A ou B) sem ser dependente.</p>
		{#each answers.adults as a, i (a.id)}
			{#if (a.age ?? 99) <= 36 && !a.irsDependent && ((a.incomeA ?? 0) > 0 || (a.incomeB ?? 0) > 0)}
				<label for="years-{i}">{label(i)}: anos anteriores com rendimentos declarados</label>
				<input id="years-{i}" type="number" inputmode="numeric" min="0" max="30" placeholder="Não sei" value={a.priorYears ?? ''} oninput={(e) => (a.priorYears = num(e.currentTarget.value))} />
			{/if}
		{/each}
	{:else if current === 'habitacao'}
		<fieldset>
			<legend>Qual é a sua situação?</legend>
			{#each [['renting', 'Arrendo a casa onde vivo'], ['buying', 'Vou comprar casa'], ['owner', 'Tenho casa própria'], ['other', 'Outra']] as [v, t] (v)}
				<label class="choice block"><input type="radio" name="tenure" value={v} bind:group={answers.tenure} /> {t}</label>
			{/each}
		</fieldset>
		{#if answers.tenure === 'renting'}
			<label for="rent">Renda mensal, €</label>
			<input id="rent" type="number" inputmode="decimal" min="0" required value={answers.rent ?? ''} oninput={(e) => (answers.rent = num(e.currentTarget.value))} />
			<label for="contract">Data do contrato de arrendamento</label>
			<input id="contract" type="date" bind:value={answers.rentContractDate} />
			<p class="help">Contratos até 15/03/2023 podem ter o apoio extraordinário à renda.</p>
			<label for="typology">Tipologia</label>
			<select id="typology" value={answers.typology ?? ''} onchange={(e) => (answers.typology = num(e.currentTarget.value))}>
				<option value="">Não sei</option>
				{#each [0, 1, 2, 3, 4, 5] as t (t)}<option value={t}>T{t}</option>{/each}
			</select>
		{:else if answers.tenure === 'buying'}
			<label for="price">Preço da casa, €</label>
			<input id="price" type="number" inputmode="decimal" min="0" required value={answers.price ?? ''} oninput={(e) => (answers.price = num(e.currentTarget.value))} />
			<label class="check"><input type="checkbox" bind:checked={answers.firstHome} /> É a primeira casa própria, para viver em permanência, e não tive casa nos últimos 3 anos</label>
			{#if answers.adults.length > 1}
				<fieldset>
					<legend>Quem vai comprar?</legend>
					{#each answers.adults as a, i (a.id)}
						<label class="check"><input type="checkbox" value={a.id} bind:group={answers.buyerIds} /> {label(i)}</label>
					{/each}
					<p class="help">Se não escolher, consideramos todos os adultos.</p>
				</fieldset>
			{/if}
		{/if}
	{:else if current === 'energia'}
		<label for="kva">Eletricidade: <Term term="kva" /></label>
		<select id="kva" bind:value={answers.kva}>
			<option value="">Não sei</option>
			{#each kvaOptions as k (k)}<option value={k}>{k.replace('.', ',')} kVA</option>{/each}
		</select>
		<label for="bill">Opcional: valor médio da fatura de eletricidade, € por mês</label>
		<input id="bill" type="number" inputmode="decimal" min="0" value={answers.electricityBill ?? ''} oninput={(e) => (answers.electricityBill = num(e.currentTarget.value))} />
		<label class="check"><input type="checkbox" bind:checked={answers.hasGas} /> Tenho gás natural canalizado</label>
		{#if answers.hasGas}
			<label for="gasbill">Opcional: valor médio da fatura de gás, € por mês</label>
			<input id="gasbill" type="number" inputmode="decimal" min="0" value={answers.gasBill ?? ''} oninput={(e) => (answers.gasBill = num(e.currentTarget.value))} />
		{/if}
	{:else if current === 'prestacoes'}
		<fieldset>
			<legend>Alguém no agregado já recebe algum destes apoios?</legend>
			{#each benefitOptions as b (b.id)}
				<label class="check"><input type="checkbox" value={b.id} bind:group={answers.benefits} /> {b.label}</label>
			{/each}
		</fieldset>
	{:else if current === 'rever'}
		<dl class="review">
			<dt>Concelho</dt><dd>{answers.municipality || '—'}</dd>
			<dt>Adultos</dt><dd>{answers.adults.map((a) => `${a.age ?? '?'} anos`).join(', ')}</dd>
			<dt>Crianças</dt><dd>{answers.children.length ? answers.children.map((c) => `${c.age ?? '?'} anos`).join(', ') : '—'}</dd>
			<dt>Rendimento anual do agregado</dt>
			<dd>{answers.adults.reduce((s, a) => s + (a.incomeA ?? 0) + (a.incomeB ?? 0) + (a.incomePension ?? 0), 0).toLocaleString('pt-PT')} €</dd>
			<dt>Habitação</dt>
			<dd>
				{#if answers.tenure === 'renting'}Arrendada, {answers.rent ?? '?'} €/mês{:else if answers.tenure === 'buying'}Compra, {answers.price?.toLocaleString('pt-PT') ?? '?'} €{:else if answers.tenure === 'owner'}Casa própria{:else}—{/if}
			</dd>
			<dt>Apoios que já recebe</dt><dd>{answers.benefits.length || 'Nenhum'}</dd>
		</dl>
		<p class="help">As respostas ficam só neste separador do browser. Ao fechar, desaparecem.</p>
	{/if}

	{#if error}<p class="error" role="alert">{error}</p>{/if}

	<div class="nav">
		{#if index > 0}<button type="button" class="secondary" onclick={() => go(-1)}>Anterior</button>{/if}
		<button type="submit">{current === 'rever' ? 'Ver resultados' : 'Seguinte'}</button>
	</div>
</form>

<style>
	form {
		max-width: 40rem;
	}
	.progress {
		margin: 0;
		color: var(--muted);
		font-size: 0.9rem;
	}
	progress {
		width: 100%;
		height: 0.4rem;
		accent-color: var(--accent);
	}
	h2:focus {
		outline: none;
	}
	fieldset {
		border: 1px solid var(--border);
		border-radius: var(--radius);
		padding: 0.8rem 1rem 1rem;
		margin: 0 0 1rem;
	}
	legend {
		font-weight: 600;
		padding: 0 0.3rem;
	}
	label {
		display: block;
		margin: 0.8rem 0 0.25rem;
	}
	label.check,
	label.choice {
		display: flex;
		gap: 0.5rem;
		align-items: flex-start;
		margin: 0.5rem 0;
	}
	.choices {
		display: flex;
		gap: 1rem;
	}
	.row {
		display: grid;
		grid-template-columns: 1fr auto;
		align-items: end;
		gap: 0.5rem;
	}
	.row label {
		grid-column: 1 / -1;
	}
	.row label.wide {
		margin-top: 0;
	}
	.help {
		color: var(--muted);
		font-size: 0.92rem;
	}
	.error {
		color: var(--error);
		font-weight: 600;
	}
	.nav {
		display: flex;
		justify-content: space-between;
		gap: 0.5rem;
		margin-top: 1.5rem;
	}
	.nav button[type='submit'] {
		margin-left: auto;
	}
	.review {
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: 0.3rem 1rem;
	}
	.review dt {
		font-weight: 600;
	}
	.review dd {
		margin: 0;
	}
</style>
