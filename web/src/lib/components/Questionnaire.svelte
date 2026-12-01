<script lang="ts">
	import { answers, needsIRSJovemStep, setAdultCount } from '#lib/answers.svelte.ts';
	import { locale, t } from '#lib/i18n.svelte.ts';
	import Term from './Term.svelte';

	let { municipalities, onsubmit }: { municipalities: string[]; onsubmit: () => void } = $props();

	type StepId = 'local' | 'agregado' | 'adultos' | 'rendimentos' | 'irsjovem' | 'habitacao' | 'energia' | 'prestacoes' | 'rever';

	const steps = $derived(
		(['local', 'agregado', 'adultos', 'rendimentos', 'irsjovem', 'habitacao', 'energia', 'prestacoes', 'rever'] as StepId[]).filter(
			(s) => s !== 'irsjovem' || needsIRSJovemStep(answers)
		)
	);
	let index = $state(0);
	const current = $derived(steps[Math.min(index, steps.length - 1)]);
	let error = $state('');
	let heading: HTMLHeadingElement | undefined = $state();

	const benefitIds = [
		'abono',
		'abono_1',
		'rsi',
		'csi',
		'psi',
		'desemprego',
		'pensao_social_invalidez',
		'pensao_social_velhice',
		'porta65',
		'apoio_renda'
	] as const;
	const kvaOptions = ['1.15', '2.3', '3.45', '4.6', '5.75', '6.9', '10.35', '13.8', '17.25', '20.7'];
	const tenures = ['renting', 'buying', 'owner', 'other'] as const;

	function validate(): string {
		if (current === 'adultos' && answers.adults.some((a) => a.age == null || a.age < 0 || a.age > 120)) return t('err.age');
		if (current === 'habitacao' && answers.tenure === 'renting' && (answers.rent == null || answers.rent <= 0)) return t('err.rent');
		if (current === 'habitacao' && answers.tenure === 'buying' && (answers.price == null || answers.price <= 0)) return t('err.price');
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
	const label = (i: number) => (answers.adults.length > 1 ? t('q.adult', { n: i + 1 }) : t('q.you'));
	const benefitsReview = $derived(answers.benefits.length ? answers.benefits.map((b) => t(`benefit.${b}` as never)).join(', ') : t('q.review.none'));
</script>

<form onsubmit={submit} novalidate aria-labelledby="step-title">
	<p class="progress" aria-live="polite">{t('step.progress', { n: index + 1, total: steps.length })}</p>
	<progress max={steps.length} value={index + 1} aria-hidden="true"></progress>
	<h2 id="step-title" tabindex="-1" bind:this={heading}>{t(`step.${current}`)}</h2>

	{#if current === 'local'}
		<label for="municipality">{t('q.municipality')}</label>
		<input id="municipality" list="municipalities" autocomplete="off" bind:value={answers.municipality} placeholder={t('q.municipality.placeholder')} />
		<datalist id="municipalities">
			{#each municipalities as m (m)}<option value={m}></option>{/each}
		</datalist>
		<p class="help">{t('q.municipality.help.pre')} <Term term="rmr" />{t('q.municipality.help.post')}</p>
	{:else if current === 'agregado'}
		<fieldset>
			<legend>{t('q.adults.legend.pre')} <Term term="agregado" />?</legend>
			<div class="choices">
				{#each [1, 2, 3, 4] as n (n)}
					<label class="choice"><input type="radio" name="adults" value={n} checked={answers.adults.length === n} onchange={() => setAdultCount(n)} /> {n}</label>
				{/each}
			</div>
		</fieldset>
		<fieldset>
			<legend>{t('q.children.legend')}</legend>
			{#each answers.children as c, i (i)}
				<div class="row">
					<label for="child-{i}">{t('q.child.age', { n: i + 1 })}</label>
					<input id="child-{i}" type="number" inputmode="numeric" min="0" max="30" value={c.age ?? ''} oninput={(e) => (c.age = num(e.currentTarget.value))} />
					<button type="button" class="link" onclick={() => answers.children.splice(i, 1)}>{t('q.child.remove')}<span class="sr-only"> {t('q.child.removeSr', { n: i + 1 })}</span></button>
					<label class="check wide"><input type="checkbox" bind:checked={c.disability} /> {t('q.disability')}</label>
				</div>
			{/each}
			<button type="button" class="secondary" onclick={() => answers.children.push({ age: null, disability: false })}>{t('q.child.add')}</button>
		</fieldset>
		{#if answers.adults.length === 1 && answers.children.length > 0}
			<label class="check"><input type="checkbox" bind:checked={answers.singleParent} /> {t('q.singleParent')}</label>
		{/if}
	{:else if current === 'adultos'}
		{#each answers.adults as a, i (a.id)}
			<fieldset>
				<legend>{label(i)}</legend>
				<label for="age-{i}">{t('q.age', { year: answers.year })}</label>
				<input id="age-{i}" type="number" inputmode="numeric" min="0" max="120" required value={a.age ?? ''} oninput={(e) => (a.age = num(e.currentTarget.value))} />
				<label class="check"><input type="checkbox" bind:checked={a.irsDependent} /> {t('q.dependent.pre')} <Term term="dependente" /> {t('q.dependent.post')}</label>
				<label class="check"><input type="checkbox" bind:checked={a.disability} /> {t('q.disability')}</label>
			</fieldset>
		{/each}
	{:else if current === 'rendimentos'}
		<p class="help">{t('q.income.help', { year: answers.year })} <Term term="catAB" label={t('q.income.catABLabel')} /></p>
		{#each answers.adults as a, i (a.id)}
			<fieldset>
				<legend>{label(i)}</legend>
				<label for="inc-a-{i}">{t('q.income.a')}</label>
				<input id="inc-a-{i}" type="number" inputmode="decimal" min="0" value={a.incomeA ?? ''} oninput={(e) => (a.incomeA = num(e.currentTarget.value))} />
				<label for="inc-b-{i}">{t('q.income.b')}</label>
				<input id="inc-b-{i}" type="number" inputmode="decimal" min="0" value={a.incomeB ?? ''} oninput={(e) => (a.incomeB = num(e.currentTarget.value))} />
				<label for="inc-p-{i}">{t('q.income.pension')}</label>
				<input id="inc-p-{i}" type="number" inputmode="decimal" min="0" value={a.incomePension ?? ''} oninput={(e) => (a.incomePension = num(e.currentTarget.value))} />
			</fieldset>
		{/each}
		<label for="prior">{t('q.income.prior', { year: answers.year - 1 })}</label>
		<input id="prior" type="number" inputmode="decimal" min="0" value={answers.priorYearIncome ?? ''} oninput={(e) => (answers.priorYearIncome = num(e.currentTarget.value))} />
		<label class="check"><input type="checkbox" bind:checked={answers.incomeDrop} /> {t('q.income.drop')}</label>
		<p class="help">{t('q.income.priorHelp')}</p>
	{:else if current === 'irsjovem'}
		<p class="help">{t('q.irsjovem.help')}</p>
		{#each answers.adults as a, i (a.id)}
			{#if (a.age ?? 99) <= 36 && !a.irsDependent && ((a.incomeA ?? 0) > 0 || (a.incomeB ?? 0) > 0)}
				<label for="years-{i}">{t('q.irsjovem.years', { who: label(i) })}</label>
				<input id="years-{i}" type="number" inputmode="numeric" min="0" max="30" placeholder={t('q.dontKnow')} value={a.priorYears ?? ''} oninput={(e) => (a.priorYears = num(e.currentTarget.value))} />
			{/if}
		{/each}
	{:else if current === 'habitacao'}
		<fieldset>
			<legend>{t('q.tenure.legend')}</legend>
			{#each tenures as v (v)}
				<label class="choice block"><input type="radio" name="tenure" value={v} bind:group={answers.tenure} /> {t(`q.tenure.${v}`)}</label>
			{/each}
		</fieldset>
		{#if answers.tenure === 'renting'}
			<label for="rent">{t('q.rent')}</label>
			<input id="rent" type="number" inputmode="decimal" min="0" required value={answers.rent ?? ''} oninput={(e) => (answers.rent = num(e.currentTarget.value))} />
			<label for="contract">{t('q.contract')}</label>
			<input id="contract" type="date" bind:value={answers.rentContractDate} />
			<p class="help">{t('q.contract.help')}</p>
			<label for="typology">{t('q.typology')}</label>
			<select id="typology" value={answers.typology ?? ''} onchange={(e) => (answers.typology = num(e.currentTarget.value))}>
				<option value="">{t('q.dontKnow')}</option>
				{#each [0, 1, 2, 3, 4, 5] as ty (ty)}<option value={ty}>T{ty}</option>{/each}
			</select>
		{:else if answers.tenure === 'buying'}
			<label for="price">{t('q.price')}</label>
			<input id="price" type="number" inputmode="decimal" min="0" required value={answers.price ?? ''} oninput={(e) => (answers.price = num(e.currentTarget.value))} />
			<label class="check"><input type="checkbox" bind:checked={answers.firstHome} /> {t('q.firstHome')}</label>
			{#if answers.adults.length > 1}
				<fieldset>
					<legend>{t('q.buyers.legend')}</legend>
					{#each answers.adults as a, i (a.id)}
						<label class="check"><input type="checkbox" value={a.id} bind:group={answers.buyerIds} /> {label(i)}</label>
					{/each}
					<p class="help">{t('q.buyers.help')}</p>
				</fieldset>
			{/if}
		{/if}
	{:else if current === 'energia'}
		<label for="kva">{t('q.kva.pre')} <Term term="kva" /></label>
		<select id="kva" bind:value={answers.kva}>
			<option value="">{t('q.dontKnow')}</option>
			{#each kvaOptions as k (k)}<option value={k}>{k.replace('.', ',')} kVA</option>{/each}
		</select>
		<label for="bill">{t('q.bill')}</label>
		<input id="bill" type="number" inputmode="decimal" min="0" value={answers.electricityBill ?? ''} oninput={(e) => (answers.electricityBill = num(e.currentTarget.value))} />
		<label class="check"><input type="checkbox" bind:checked={answers.hasGas} /> {t('q.gas')}</label>
		{#if answers.hasGas}
			<label for="gasbill">{t('q.gasbill')}</label>
			<input id="gasbill" type="number" inputmode="decimal" min="0" value={answers.gasBill ?? ''} oninput={(e) => (answers.gasBill = num(e.currentTarget.value))} />
		{/if}
	{:else if current === 'prestacoes'}
		<fieldset>
			<legend>{t('q.benefits.legend')}</legend>
			{#each benefitIds as b (b)}
				<label class="check"><input type="checkbox" value={b} bind:group={answers.benefits} /> {t(`benefit.${b}`)}</label>
			{/each}
		</fieldset>
	{:else if current === 'rever'}
		<dl class="review">
			<dt>{t('q.review.municipality')}</dt><dd>{answers.municipality || '—'}</dd>
			<dt>{t('q.review.adults')}</dt><dd>{answers.adults.map((a) => t('q.review.years', { n: a.age ?? '?' })).join(', ')}</dd>
			<dt>{t('q.review.children')}</dt><dd>{answers.children.length ? answers.children.map((c) => t('q.review.years', { n: c.age ?? '?' })).join(', ') : '—'}</dd>
			<dt>{t('q.review.income')}</dt>
			<dd>{answers.adults.reduce((s, a) => s + (a.incomeA ?? 0) + (a.incomeB ?? 0) + (a.incomePension ?? 0), 0).toLocaleString(locale())} €</dd>
			<dt>{t('q.review.housing')}</dt>
			<dd>
				{#if answers.tenure === 'renting'}{t('q.review.rented', { rent: answers.rent ?? '?' })}{:else if answers.tenure === 'buying'}{t('q.review.buying', { price: answers.price?.toLocaleString(locale()) ?? '?' })}{:else if answers.tenure === 'owner'}{t('q.review.owner')}{:else}—{/if}
			</dd>
			<dt>{t('q.review.benefits')}</dt><dd>{benefitsReview}</dd>
		</dl>
		<p class="help">{t('q.review.help')}</p>
	{/if}

	{#if error}<p class="error" role="alert">{error}</p>{/if}

	<div class="nav">
		{#if index > 0}<button type="button" class="secondary" onclick={() => go(-1)}>{t('nav.prev')}</button>{/if}
		<button type="submit">{current === 'rever' ? t('nav.results') : t('nav.next')}</button>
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
