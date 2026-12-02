<script lang="ts">
	import { answers, needsIRSJovemStep, setAdultCount } from '#lib/answers.svelte.ts';
	import { locale, t } from '#lib/i18n.svelte.ts';
	import Term from './Term.svelte';
	import Icon, { type IconName } from './Icon.svelte';

	let { municipalities, onsubmit, busy = false }: { municipalities: string[]; onsubmit: () => void; busy?: boolean } = $props();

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
	const tenureIcon: Record<(typeof tenures)[number], IconName> = { renting: 'filePlus', buying: 'home', owner: 'check', other: 'help' };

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

<form class="panel" onsubmit={submit} novalidate aria-labelledby="step-title">
	<div class="step-head">
		<p class="progress" aria-live="polite">{t('step.progress', { n: index + 1, total: steps.length })}</p>
		<div class="bar" aria-hidden="true">
			{#each steps as s, i (s)}<span class:done={i < index} class:now={i === index}></span>{/each}
		</div>
		<h2 id="step-title" tabindex="-1" bind:this={heading}>{t(`step.${current}`)}</h2>
	</div>

	<div class="fields">
	{#key current}
	<div class="rise">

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
					<label class="pill"><input type="radio" name="adults" value={n} checked={answers.adults.length === n} onchange={() => setAdultCount(n)} /> {n}</label>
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
					<label class="check wide"><input type="checkbox" bind:checked={c.support} /> {t('q.disabilitySupport')}</label>
					{#if c.age == null || c.age <= 3}
						<label class="check wide"><input type="checkbox" bind:checked={c.creche} /> {t('q.creche')}</label>
					{/if}
				</div>
			{/each}
			<button type="button" class="secondary add" onclick={() => answers.children.push({ age: null, disability: false, support: false, creche: false })}><span class="plus" aria-hidden="true">+</span>{t('q.child.add')}</button>
		</fieldset>
		{#if answers.adults.length === 1 && answers.children.length > 0}
			<label class="check"><input type="checkbox" bind:checked={answers.singleParent} /> {t('q.singleParent')}</label>
		{/if}
		<fieldset>
			<legend>{t('q.pregnancy.legend')}</legend>
			<div class="cards">
				{#each [0, 1, 2, 3] as n (n)}
					<label class="choice"><input type="radio" name="pregnancy" value={n} bind:group={answers.expectedBabies} /> {t(`q.pregnancy.${n}` as 'q.pregnancy.0')}</label>
				{/each}
			</div>
			<p class="help">{t('q.pregnancy.help')}</p>
		</fieldset>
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
			<div class="cards">
				{#each tenures as v (v)}
					<label class="choice"><input type="radio" name="tenure" value={v} bind:group={answers.tenure} /><Icon name={tenureIcon[v]} /> {t(`q.tenure.${v}`)}</label>
				{/each}
			</div>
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
			<fieldset>
				<legend>{t('q.rentArea.legend')}</legend>
				<div class="cards">
					{#each ['historic', 'interior', 'none', 'unknown'] as const as v (v)}
						<label class="choice"><input type="radio" name="rentArea" value={v} bind:group={answers.rentArea} /> {t(`q.rentArea.${v}`)}</label>
					{/each}
				</div>
				<p class="help">{t('q.rentArea.help')}</p>
			</fieldset>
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
			<div class="cards">
				{#each benefitIds as b (b)}
					<label class="choice"><input type="checkbox" value={b} bind:group={answers.benefits} /> {t(`benefit.${b}`)}</label>
				{/each}
			</div>
		</fieldset>
	{:else if current === 'rever'}
		<dl class="review">
			<dt>{t('q.review.municipality')}</dt><dd>{answers.municipality || '—'}</dd>
			<dt>{t('q.review.adults')}</dt><dd>{answers.adults.map((a) => t('q.review.years', { n: a.age ?? '?' })).join(', ')}</dd>
			<dt>{t('q.review.children')}</dt><dd>{answers.children.length ? answers.children.map((c) => t('q.review.years', { n: c.age ?? '?' })).join(', ') : '—'}</dd>
			{#if answers.expectedBabies > 0}<dt>{t('q.review.pregnancy')}</dt><dd>{t(`q.pregnancy.${answers.expectedBabies}` as 'q.pregnancy.1')}</dd>{/if}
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

	</div>
	{/key}
	</div>

	{#if error}<p class="error" role="alert">{error}</p>{/if}
	{#if busy}<p class="sr-only" aria-live="polite">{t('page.calculating')}</p>{/if}

	<div class="nav">
		{#if index > 0}<button type="button" class="ghost" onclick={() => go(-1)}><Icon name="arrowLeft" size={18} />{t('nav.prev')}</button>{/if}
		<button type="submit" class:primary={current === 'rever'} disabled={busy}>{current === 'rever' ? t('nav.results') : t('nav.next')}<Icon name={current === 'rever' ? 'sparkle' : 'arrowRight'} size={18} /></button>
	</div>
</form>

<style>
	form {
		max-width: 44rem;
		margin: 0 auto;
		padding: clamp(1.25rem, 4vw, 2.25rem);
	}
	.step-head {
		margin-bottom: 0.5rem;
	}
	.progress {
		margin: 0 0 0.6rem;
		color: var(--muted);
		font-size: 0.88rem;
		font-weight: 600;
		letter-spacing: 0.02em;
	}
	.bar {
		display: flex;
		gap: 0.3rem;
	}
	.bar span {
		flex: 1;
		height: 0.35rem;
		border-radius: 999px;
		background: var(--surface-3);
		transition: background 0.3s var(--ease);
	}
	.bar span.done {
		background: var(--accent);
	}
	.bar span.now {
		background: linear-gradient(90deg, var(--accent), var(--gold));
	}
	h2 {
		margin: 1.25rem 0 0.25rem;
		font-size: clamp(1.5rem, 3.5vw, 1.9rem);
	}
	h2:focus {
		outline: none;
	}
	.fields {
		min-height: 8rem;
	}
	fieldset {
		border: 0;
		border-top: 1px solid var(--border);
		padding: 1rem 0 0.5rem;
		margin: 1rem 0 0;
		min-width: 0;
	}
	fieldset:first-child {
		border-top: 0;
	}
	legend {
		font-weight: 650;
		font-size: 1.05rem;
		padding: 0;
		float: left;
		width: 100%;
		margin-bottom: 0.5rem;
	}
	legend + * {
		clear: both;
	}
	label {
		display: block;
		margin: 1rem 0 0.35rem;
		font-weight: 550;
	}
	label.check {
		display: flex;
		gap: 0.65rem;
		align-items: flex-start;
		margin: 0.75rem 0;
		font-weight: 400;
		cursor: pointer;
	}
	/* Selectable cards (radio / checkbox inside a label) */
	.cards {
		display: grid;
		gap: 0.6rem;
		grid-template-columns: repeat(auto-fit, minmax(15rem, 1fr));
		clear: both;
	}
	label.choice {
		display: flex;
		align-items: center;
		gap: 0.7rem;
		margin: 0;
		padding: 0.85rem 1rem;
		border: 1.5px solid var(--border);
		border-radius: var(--radius);
		background: var(--surface);
		font-weight: 500;
		cursor: pointer;
		transition:
			border-color 0.15s,
			background 0.15s,
			box-shadow 0.15s;
	}
	label.choice:hover {
		border-color: var(--border-strong);
		background: var(--surface-2);
	}
	label.choice:has(:checked) {
		border-color: var(--accent);
		background: var(--accent-soft);
		box-shadow: 0 0 0 1px var(--accent);
	}
	label.choice:has(:focus-visible),
	label.pill:has(:focus-visible) {
		box-shadow: var(--ring);
	}
	label.choice :global(.icon) {
		color: var(--accent-text);
	}
	/* Segmented number picker */
	.choices {
		display: flex;
		gap: 0.5rem;
		clear: both;
	}
	label.pill {
		position: relative;
		display: grid;
		place-items: center;
		width: 3.4rem;
		height: 3.4rem;
		margin: 0;
		border: 1.5px solid var(--border);
		border-radius: var(--radius);
		background: var(--surface);
		font-size: 1.15rem;
		font-weight: 650;
		cursor: pointer;
		transition:
			border-color 0.15s,
			background 0.15s;
	}
	label.pill input {
		position: absolute;
		opacity: 0;
		inset: 0;
		width: 100%;
		height: 100%;
		margin: 0;
		cursor: pointer;
	}
	label.pill:hover {
		border-color: var(--border-strong);
	}
	label.pill:has(:checked) {
		border-color: var(--accent);
		background: var(--accent);
		color: var(--on-accent);
	}
	.row {
		display: grid;
		grid-template-columns: 1fr auto;
		align-items: end;
		gap: 0.5rem;
		padding: 0.25rem 0 0.75rem;
		border-bottom: 1px dashed var(--border);
		margin-bottom: 0.75rem;
	}
	.row label {
		grid-column: 1 / -1;
	}
	.row label.wide {
		margin-top: 0;
	}
	.add {
		margin-top: 0.5rem;
	}
	.plus {
		font-size: 1.25rem;
		line-height: 1;
		font-weight: 500;
	}
	.help {
		color: var(--muted);
		font-size: 0.93rem;
	}
	.error {
		color: var(--error);
		background: var(--error-soft);
		font-weight: 600;
		padding: 0.65rem 0.9rem;
		border-radius: var(--radius-sm);
		margin: 1rem 0 0;
	}
	.nav {
		display: flex;
		justify-content: space-between;
		gap: 0.5rem;
		margin-top: 2rem;
		padding-top: 1.25rem;
		border-top: 1px solid var(--border);
	}
	.nav button[type='submit'] {
		margin-left: auto;
		min-width: 9rem;
	}
	.review {
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: 0;
		margin: 1rem 0;
		border: 1px solid var(--border);
		border-radius: var(--radius);
		overflow: hidden;
	}
	.review dt,
	.review dd {
		margin: 0;
		padding: 0.7rem 1rem;
		border-bottom: 1px solid var(--border);
	}
	.review dt {
		font-weight: 600;
		background: var(--surface-2);
		color: var(--muted);
		font-size: 0.95rem;
	}
	.review dt:nth-last-of-type(1),
	.review dd:last-child {
		border-bottom: 0;
	}
	@media (max-width: 30rem) {
		.review {
			grid-template-columns: 1fr;
		}
		.review dt {
			border-bottom: 0;
			padding-bottom: 0.15rem;
		}
	}
</style>
