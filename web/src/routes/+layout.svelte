<script lang="ts">
	import '../app.css';
	import { resolve } from '$app/paths';
	import { goto } from '$app/navigation';
	import { reset } from '#lib/answers.svelte.ts';
	import { session } from '#lib/session.svelte.ts';
	import { SOURCE_URL } from '#lib/site.ts';
	import { forget } from '#lib/resume.ts';
	import { i18n, setLang, t } from '#lib/i18n.svelte.ts';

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

<a class="skip" href="#main">{t('skip')}</a>
<header class="site">
	<a class="brand" href={resolve('/')}>{t('brand')}</a>
	<div class="header-actions">
		<button
			type="button"
			class="link lang"
			lang={i18n.lang === 'pt' ? 'en' : 'pt-PT'}
			title={t('lang.switchLabel')}
			onclick={() => setLang(i18n.lang === 'pt' ? 'en' : 'pt')}>{t('lang.switch')}</button
		>
		<button type="button" class="danger" onclick={clearAll}>{t('clearAll')}</button>
	</div>
</header>
<p class="sr-only" aria-live="polite">{cleared ? t('cleared') : ''}</p>

<main id="main">
	{@render children()}
</main>

<footer class="site no-print">
	<nav aria-label={t('footer.nav')}>
		<a href={resolve('/privacidade')}>{t('footer.privacy')}</a>
		<a href={resolve('/metodologia')}>{t('footer.method')}</a>
	</nav>
	<p>{t('footer.independent')}</p>
	<p>
		{t('footer.licence')}
		{#if SOURCE_URL}<a href={SOURCE_URL} rel="noopener noreferrer">{t('footer.source')}</a>.{/if}
	</p>
	<p>{t('footer.verified')}: <span data-testid="last-verified">01/12/2026</span>.</p>
</footer>
