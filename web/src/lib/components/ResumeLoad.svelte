<script lang="ts">
	// Shown on the intro screen when an encrypted save exists in this browser.
	import { answers } from '#lib/answers.svelte.ts';
	import { forget, load } from '#lib/resume.ts';
	import { locale, t, tError } from '#lib/i18n.svelte.ts';
	import Icon from './Icon.svelte';

	let { savedAt, onresumed, onforget }: { savedAt: string; onresumed: () => void; onforget: () => void } = $props();
	let passphrase = $state('');
	let error = $state('');

	async function resume(e: SubmitEvent) {
		e.preventDefault();
		try {
			Object.assign(answers, await load(passphrase));
			passphrase = '';
			onresumed();
		} catch (err) {
			error = tError(err);
		}
	}
	function discard() {
		forget();
		onforget();
	}
	const when = $derived(new Date(savedAt).toLocaleString(locale(), { dateStyle: 'short', timeStyle: 'short' }));
</script>

<section class="saved" aria-labelledby="saved-title">
	<h2 id="saved-title"><Icon name="lock" />{t('resume.found')}</h2>
	<p class="help">{t('resume.when', { when })}</p>
	<form onsubmit={resume}>
		<label for="resume-load-pass">{t('resume.passLoad')}</label>
		<input id="resume-load-pass" type="password" autocomplete="current-password" bind:value={passphrase} />
		<div class="actions">
			<button type="submit">{t('resume.continue')}</button>
			<button type="button" class="secondary" onclick={discard}>{t('resume.discard')}</button>
		</div>
	</form>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
</section>

<style>
	.saved {
		border: 1px solid var(--border);
		border-radius: var(--radius);
		padding: 1rem 1.2rem 1.2rem;
		margin: 0 0 1.5rem;
		background: var(--surface);
		box-shadow: var(--shadow-sm);
		max-width: 34rem;
	}
	h2 {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		font-size: 1.15rem;
		margin: 0 0 0.25rem;
	}
	h2 :global(.icon) {
		color: var(--accent-text);
	}
	label {
		display: block;
		margin: 0.6rem 0 0.35rem;
		font-weight: 550;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
		margin-top: 0.8rem;
	}
	.help {
		color: var(--muted);
		font-size: 0.92rem;
		margin: 0;
	}
	.error {
		color: var(--error);
		font-weight: 600;
	}
</style>
