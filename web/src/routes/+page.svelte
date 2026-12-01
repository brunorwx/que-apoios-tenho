<script lang="ts">
	import { onMount } from 'svelte';
	import { answers, toHousehold } from '#lib/answers.svelte.ts';
	import { evaluate, loadEngine, meta } from '#lib/engine.ts';
	import { session } from '#lib/session.svelte.ts';
	import Questionnaire from '#lib/components/Questionnaire.svelte';
	import Results from '#lib/components/Results.svelte';
	import ResumeLoad from '#lib/components/ResumeLoad.svelte';
	import ResumeSave from '#lib/components/ResumeSave.svelte';
	import { hasSaved } from '#lib/resume.ts';
	import { i18n, t } from '#lib/i18n.svelte.ts';
	import { asset } from '$app/paths';
	import Icon, { type IconName } from '#lib/components/Icon.svelte';

	const features: { n: 1 | 2 | 3 | 4; icon: IconName }[] = [
		{ n: 1, icon: 'clock' },
		{ n: 2, icon: 'lock' },
		{ n: 3, icon: 'building' },
		{ n: 4, icon: 'scale' }
	];

	let municipalities: string[] = $state([]);
	let engineError = $state('');
	let busy = $state(false);
	let savedAt: string | undefined = $state();

	// The engine (Go → WASM) starts only when it is needed, so the first
	// paint is not blocked; its file is prefetched while the page is idle.
	async function ensureEngine() {
		try {
			await loadEngine();
			if (!municipalities.length) municipalities = (await meta()).municipalities.map(titleCase);
		} catch (e) {
			engineError = e instanceof Error ? e.message : String(e);
		}
	}

	function start() {
		session.view = 'form';
		void ensureEngine();
	}

	onMount(() => {
		savedAt = hasSaved();
		// Already past the intro (e.g. client-side navigation back): load now.
		if (session.view !== 'intro') void ensureEngine();
	});

	// Re-evaluate in the new language when it changes on the results page.
	let shownLang = i18n.lang;
	$effect(() => {
		const lang = i18n.lang;
		if (lang !== shownLang) {
			shownLang = lang;
			if (session.view === 'results') void showResults();
		}
	});

	function titleCase(s: string): string {
		const small = new Set(['DE', 'DA', 'DO', 'DAS', 'DOS', 'E', 'A']);
		return s
			.toLowerCase()
			.split(' ')
			.map((w, i) => (i > 0 && small.has(w.toUpperCase()) ? w : w.charAt(0).toUpperCase() + w.slice(1)))
			.join(' ');
	}

	async function showResults() {
		busy = true;
		try {
			session.response = await evaluate({ ...toHousehold(answers), lang: i18n.lang });
			session.view = 'results';
		} catch (e) {
			engineError = e instanceof Error ? e.message : String(e);
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head>
	<title>{t('page.title')}</title>
	<link rel="prefetch" href={asset('engine.wasm')} as="fetch" type="application/wasm" crossorigin="anonymous" />
	<link rel="prefetch" href={asset('wasm_exec.js')} as="script" />
</svelte:head>

{#if engineError}
	<p class="error" role="alert">{t('page.error')} {engineError}</p>
{/if}

{#if session.view === 'intro'}
	<section class="intro rise">
		<div class="hero">
			<div class="hero-copy">
				<p class="eyebrow"><Icon name="sparkle" size={16} />{t('intro.eyebrow')}</p>
				<h1>{t('intro.title')}</h1>
				<p class="lead">{t('intro.lead')}</p>
				{#if savedAt}
					<ResumeLoad {savedAt} onresumed={start} onforget={() => (savedAt = undefined)} />
				{/if}
				<div class="cta">
					<button type="button" class="primary" onclick={start}>{t('intro.start')}<Icon name="arrowRight" /></button>
					<span class="cta-note"><Icon name="shield" size={18} />{t('intro.ctaNote')}</span>
				</div>
			</div>

			<div class="preview" aria-hidden="true">
				<div class="preview-total">
					<span>{t('intro.preview.label')}</span>
					<strong>8 000 €</strong>
					<small>{t('results.totalAnnual')}</small>
				</div>
				<div class="preview-row">
					<span class="dot auto"><Icon name="zap" size={16} /></span>
					<span class="preview-name">{t('intro.preview.rent')}<small>{t('card.automatic')}</small></span>
					<b>2 400 €</b>
				</div>
				<div class="preview-row">
					<span class="dot"><Icon name="filePlus" size={16} /></span>
					<span class="preview-name">Porta 65 Jovem<small>{t('intro.preview.apply')}</small></span>
					<b>5 400 €</b>
				</div>
				<div class="preview-row">
					<span class="dot"><Icon name="filePlus" size={16} /></span>
					<span class="preview-name">IRS Jovem<small>{t('intro.preview.apply')}</small></span>
					<b>600 €</b>
				</div>
			</div>
		</div>

		<h2 class="sr-only">{t('intro.features')}</h2>
		<ul class="features">
			{#each features as f (f.n)}
				<li>
					<span class="feature-icon"><Icon name={f.icon} size={22} /></span>
					<h3>{t(`intro.f${f.n}.title`)}</h3>
					<p>{t(`intro.f${f.n}.text`)}</p>
				</li>
			{/each}
		</ul>
		<p class="included">{t('intro.included')}</p>
	</section>
{:else if session.view === 'form'}
	<h1 class="sr-only">{t('page.questionnaire')}</h1>
	<Questionnaire {municipalities} onsubmit={showResults} {busy} />
	<ResumeSave />
{:else if session.response}
	<h1 class="sr-only">{t('page.results')}</h1>
	<Results response={session.response} onedit={() => (session.view = 'form')} />
	<ResumeSave />
{/if}

<style>
	.hero {
		display: grid;
		gap: 2.5rem;
		align-items: center;
		padding: clamp(0.5rem, 4vw, 2.5rem) 0 1rem;
	}
	@media (min-width: 56rem) {
		.hero {
			grid-template-columns: 1.15fr 0.85fr;
			gap: 3.5rem;
		}
	}
	.eyebrow {
		display: inline-flex;
		align-items: center;
		gap: 0.45rem;
		margin: 0;
		padding: 0.35rem 0.85rem;
		border-radius: 999px;
		background: var(--surface);
		border: 1px solid var(--border);
		box-shadow: var(--shadow-sm);
		color: var(--accent-text);
		font-size: 0.88rem;
		font-weight: 600;
	}
	h1 {
		margin-top: 1rem;
		background: linear-gradient(120deg, var(--text) 30%, var(--accent-text));
		-webkit-background-clip: text;
		background-clip: text;
		color: transparent;
	}
	.lead {
		font-size: clamp(1.1rem, 2.2vw, 1.3rem);
		color: var(--muted);
		max-width: 34rem;
		margin: 0 0 1.75rem;
	}
	.cta {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 1rem 1.25rem;
	}
	.cta-note {
		display: inline-flex;
		align-items: center;
		gap: 0.4rem;
		color: var(--muted);
		font-size: 0.95rem;
	}

	/* Decorative sample result */
	.preview {
		position: relative;
		background: var(--surface);
		border: 1px solid var(--border);
		border-radius: var(--radius-lg);
		box-shadow: var(--shadow-lg);
		padding: 1rem;
		transform: rotate(1.2deg);
		max-width: 26rem;
		width: 100%;
		justify-self: center;
	}
	.preview::before {
		content: '';
		position: absolute;
		inset: -1.5rem -1.5rem auto auto;
		width: 7rem;
		height: 7rem;
		border-radius: 50%;
		background: radial-gradient(circle, var(--gold), transparent 70%);
		opacity: 0.45;
		z-index: -1;
	}
	.preview-total {
		display: grid;
		gap: 0.1rem;
		padding: 1.1rem 1.25rem;
		margin-bottom: 0.5rem;
		border-radius: var(--radius);
		background: linear-gradient(135deg, var(--hero-1), var(--hero-2));
		color: #fff;
	}
	.preview-total span {
		font-size: 0.8rem;
		text-transform: uppercase;
		letter-spacing: 0.08em;
		opacity: 0.85;
	}
	.preview-total strong {
		font-size: 2.2rem;
		letter-spacing: -0.03em;
		line-height: 1.1;
	}
	.preview-total small {
		font-size: 0.9rem;
		opacity: 0.9;
	}
	.preview-row {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		padding: 0.7rem 0.4rem;
		border-bottom: 1px solid var(--border);
		font-size: 0.95rem;
	}
	.preview-row:last-child {
		border-bottom: 0;
	}
	.preview-name {
		flex: 1;
		display: grid;
		font-weight: 600;
		line-height: 1.3;
	}
	.preview-name small {
		font-weight: 400;
		color: var(--muted);
		font-size: 0.82rem;
	}
	.preview-row b {
		font-variant-numeric: tabular-nums;
	}
	.dot {
		display: grid;
		place-items: center;
		width: 2rem;
		height: 2rem;
		border-radius: 10px;
		background: var(--likely-soft);
		color: var(--likely);
	}
	.dot.auto {
		background: var(--ok-soft);
		color: var(--ok);
	}

	.features {
		list-style: none;
		padding: 0;
		margin: 2.5rem 0 1.5rem;
		display: grid;
		gap: 1rem;
		grid-template-columns: repeat(auto-fit, minmax(14rem, 1fr));
	}
	.features li {
		background: var(--surface);
		border: 1px solid var(--border);
		border-radius: var(--radius);
		padding: 1.1rem 1.2rem;
		box-shadow: var(--shadow-sm);
		transition:
			transform 0.2s var(--ease),
			box-shadow 0.2s;
	}
	.features li:hover {
		transform: translateY(-2px);
		box-shadow: var(--shadow);
	}
	.features h3 {
		margin: 0.8rem 0 0.25rem;
		font-size: 1.05rem;
	}
	.features p {
		margin: 0;
		color: var(--muted);
		font-size: 0.95rem;
	}
	.feature-icon {
		display: grid;
		place-items: center;
		width: 2.6rem;
		height: 2.6rem;
		border-radius: 12px;
		background: var(--accent-soft);
		color: var(--accent-text);
	}
	.included {
		color: var(--muted);
		font-size: 0.92rem;
		max-width: 48rem;
	}
	.error {
		color: var(--error);
		font-weight: 600;
		background: var(--error-soft);
		padding: 0.75rem 1rem;
		border-radius: var(--radius-sm);
	}
</style>
