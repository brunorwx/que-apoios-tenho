<script lang="ts">
	import '../app.css';
	import { resolve } from '$app/paths';
	import { goto } from '$app/navigation';
	import { reset } from '#lib/answers.svelte.ts';
	import { session } from '#lib/session.svelte.ts';
	import { SOURCE_URL } from '#lib/site.ts';
	import { forget } from '#lib/resume.ts';

	let { children } = $props();
	let cleared = $state(false);

	function clearAll() {
		reset();
		forget();
		session.view = 'intro';
		session.response = undefined;
		cleared = true;
		setTimeout(() => (cleared = false), 4000);
		void goto(resolve('/'));
	}
</script>

<a class="skip" href="#main">Saltar para o conteúdo</a>
<header class="site">
	<a class="brand" href={resolve('/')}>Que apoios tenho?</a>
	<button type="button" class="danger" onclick={clearAll}>Apagar tudo</button>
</header>
<p class="sr-only" aria-live="polite">{cleared ? 'Todas as respostas foram apagadas.' : ''}</p>

<main id="main">
	{@render children()}
</main>

<footer class="site no-print">
	<nav aria-label="Rodapé">
		<a href={resolve('/privacidade')}>Privacidade</a>
		<a href={resolve('/metodologia')}>Como funciona e fontes</a>
	</nav>
	<p>Projeto independente e de código aberto. Não é um serviço do Estado. As estimativas não são vinculativas.</p>
	<p>
		Código sob a licença AGPL-3.0; regras e parâmetros sob CC BY 4.0.
		{#if SOURCE_URL}<a href={SOURCE_URL} rel="noopener noreferrer">Ver o código-fonte</a>.{/if}
	</p>
	<p>Última verificação das regras: <span data-testid="last-verified">01/12/2026</span>.</p>
</footer>
