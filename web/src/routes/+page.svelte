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
	<section class="intro">
		<h1>{t('intro.title')}</h1>
		<p class="lead">{t('intro.lead')}</p>
		<ul class="promises">
			<!-- eslint-disable-next-line svelte/no-at-html-tags -- static, trusted dictionary strings -->
			<li>{@html t('intro.p1')}</li>
			<!-- eslint-disable-next-line svelte/no-at-html-tags -->
			<li>{@html t('intro.p2')}</li>
			<!-- eslint-disable-next-line svelte/no-at-html-tags -->
			<li>{@html t('intro.p3')}</li>
			<!-- eslint-disable-next-line svelte/no-at-html-tags -->
			<li>{@html t('intro.p4')}</li>
		</ul>
		{#if savedAt}
			<ResumeLoad {savedAt} onresumed={start} onforget={() => (savedAt = undefined)} />
		{/if}
		<button type="button" class="primary" onclick={start}>{t('intro.start')}</button>
		<p class="help">{t('intro.included')}</p>
	</section>
{:else if session.view === 'form'}
	<h1 class="sr-only">{t('page.questionnaire')}</h1>
	<Questionnaire {municipalities} onsubmit={showResults} />
	{#if busy}<p aria-live="polite">{t('page.calculating')}</p>{/if}
	<ResumeSave />
{:else if session.response}
	<h1 class="sr-only">{t('page.results')}</h1>
	<Results response={session.response} onedit={() => (session.view = 'form')} />
	<ResumeSave />
{/if}

<style>
	.intro {
		max-width: 40rem;
	}
	.lead {
		font-size: 1.2rem;
	}
	.promises {
		padding-left: 1.2rem;
		line-height: 1.6;
	}
	.help {
		color: var(--muted);
		font-size: 0.92rem;
		margin-top: 1.5rem;
	}
	.error {
		color: var(--error);
		font-weight: 600;
	}
</style>
