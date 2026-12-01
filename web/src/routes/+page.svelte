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

	let municipalities: string[] = $state([]);
	let engineError = $state('');
	let busy = $state(false);
	let savedAt: string | undefined = $state();

	onMount(async () => {
		savedAt = hasSaved();
		try {
			await loadEngine();
			municipalities = (await meta()).municipalities.map(titleCase);
		} catch (e) {
			engineError = e instanceof Error ? e.message : String(e);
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
			session.response = await evaluate(toHousehold(answers));
			session.view = 'results';
		} catch (e) {
			engineError = e instanceof Error ? e.message : String(e);
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head>
	<title>Que apoios tenho? — apoios públicos em Portugal</title>
</svelte:head>

{#if engineError}
	<p class="error" role="alert">Ocorreu um problema: {engineError}</p>
{/if}

{#if session.view === 'intro'}
	<section class="intro">
		<h1>Que apoios tenho?</h1>
		<p class="lead">Responda a algumas perguntas e veja que apoios públicos pode ter, quanto valem por ano e como os pedir.</p>
		<ul class="promises">
			<li><strong>Cerca de 3 minutos</strong>, sem registo.</li>
			<li><strong>Nada sai do seu dispositivo.</strong> As contas são feitas aqui, no seu browser.</li>
			<li><strong>Vários organismos:</strong> Finanças, Segurança Social, Habitação e Energia.</li>
			<li><strong>Explicado:</strong> porque tem (ou não) direito, com a lei de cada regra.</li>
		</ul>
		{#if savedAt}
			<ResumeLoad {savedAt} onresumed={() => (session.view = 'form')} onforget={() => (savedAt = undefined)} />
		{/if}
		<button type="button" class="primary" onclick={() => (session.view = 'form')}>Começar</button>
		<p class="help">Apoios incluídos: IRS Jovem, isenção de IMT jovem, garantia pública na compra de casa, Porta 65 Jovem, apoio extraordinário à renda, abono de família e Garantia para a Infância, tarifa social de energia.</p>
	</section>
{:else if session.view === 'form'}
	<h1 class="sr-only">Questionário</h1>
	<Questionnaire {municipalities} onsubmit={showResults} />
	{#if busy}<p aria-live="polite">A calcular…</p>{/if}
	<ResumeSave />
{:else if session.response}
	<h1 class="sr-only">Resultados</h1>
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
