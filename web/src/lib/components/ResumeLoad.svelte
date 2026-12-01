<script lang="ts">
	// Shown on the intro screen when an encrypted save exists in this browser.
	import { answers } from '#lib/answers.svelte.ts';
	import { forget, load } from '#lib/resume.ts';
	import { locale, t, tError } from '#lib/i18n.svelte.ts';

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
	<h2 id="saved-title">{t('resume.found')}</h2>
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
		padding: 0.5rem 1rem 1rem;
		margin: 1.5rem 0;
		background: var(--surface);
	}
	label {
		display: block;
		margin: 0.6rem 0 0.25rem;
	}
	input {
		width: 100%;
		max-width: 22rem;
		min-height: 2.75rem;
		padding: 0.45rem 0.6rem;
		border: 1px solid var(--muted);
		border-radius: 6px;
		background: var(--surface);
		color: var(--text);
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
	}
	.error {
		color: var(--error);
		font-weight: 600;
	}
</style>
