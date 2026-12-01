<script lang="ts">
	// Opt-in, passphrase-encrypted save of the current answers on this device.
	import { answers } from '#lib/answers.svelte.ts';
	import { minPassphrase, save } from '#lib/resume.ts';
	import { t, tError } from '#lib/i18n.svelte.ts';

	let open = $state(false);
	let passphrase = $state('');
	let message = $state('');
	let busy = $state(false);

	async function doSave(e: SubmitEvent) {
		e.preventDefault();
		busy = true;
		try {
			await save($state.snapshot(answers), passphrase);
			message = t('resume.saved');
			passphrase = '';
		} catch (err) {
			message = tError(err);
		} finally {
			busy = false;
		}
	}
</script>

<details class="resume no-print" bind:open>
	<summary>{t('resume.summary')}</summary>
	<p class="help">{t('resume.help')}</p>
	<form onsubmit={doSave} novalidate>
		<label for="resume-pass">{t('resume.pass', { n: minPassphrase() })}</label>
		<input id="resume-pass" type="password" autocomplete="new-password" minlength={minPassphrase()} bind:value={passphrase} />
		<button type="submit" class="secondary" disabled={busy}>{t('resume.save')}</button>
	</form>
	{#if message}<p role="status">{message}</p>{/if}
</details>

<style>
	.resume {
		margin-top: 2rem;
		border-top: 1px solid var(--border);
		padding-top: 1rem;
	}
	summary {
		cursor: pointer;
		color: var(--accent);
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
		margin-bottom: 0.6rem;
	}
	.help {
		color: var(--muted);
		font-size: 0.92rem;
	}
</style>
