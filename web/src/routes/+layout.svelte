<script lang="ts">
	import '../app.css';
	import { resolve } from '$app/paths';
	import { goto } from '$app/navigation';
	import { reset } from '#lib/answers.svelte.ts';
	import { session } from '#lib/session.svelte.ts';
	import { SOURCE_URL } from '#lib/site.ts';
	import { forget } from '#lib/resume.ts';
	import { i18n, setLang, t } from '#lib/i18n.svelte.ts';
	import Icon from '#lib/components/Icon.svelte';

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
	<div class="header-inner">
		<a class="brand" href={resolve('/')}><span class="brand-mark" aria-hidden="true">€?</span>{t('brand')}</a>
		<div class="header-actions">
			<button
				type="button"
				class="ghost lang"
				lang={i18n.lang === 'pt' ? 'en' : 'pt-PT'}
				title={t('lang.switchLabel')}
				onclick={() => setLang(i18n.lang === 'pt' ? 'en' : 'pt')}><Icon name="globe" size={18} />{t('lang.switch')}</button
			>
			<button type="button" class="danger" onclick={clearAll}><Icon name="trash" size={18} /><span class="clear-label">{t('clearAll')}</span></button>
		</div>
	</div>
</header>
<p class="sr-only" aria-live="polite">{cleared ? t('cleared') : ''}</p>

<main id="main">
	{@render children()}
</main>

<footer class="site no-print">
	<div class="footer-inner">
		<nav aria-label={t('footer.nav')}>
			<a href={resolve('/privacidade')}>{t('footer.privacy')}</a>
			<a href={resolve('/metodologia')}>{t('footer.method')}</a>
			{#if SOURCE_URL}<a href={SOURCE_URL} rel="noopener noreferrer">{t('footer.source')}</a>{/if}
		</nav>
		<p>{t('footer.independent')}</p>
		<p>{t('footer.licence')}</p>
		<p>{t('footer.verified')}: <span data-testid="last-verified">01/12/2026</span>.</p>
	</div>
</footer>
