<script lang="ts">
	// Opt-in, passphrase-encrypted save of the current answers on this device.
	import { answers } from '#lib/answers.svelte.ts';
	import { minPassphrase, save } from '#lib/resume.ts';
	import { t, tError } from '#lib/i18n.svelte.ts';
	import Icon from './Icon.svelte';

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
	<summary><Icon name="save" size={18} />{t('resume.summary')}<span class="chev"><Icon name="chevronDown" size={18} /></span></summary>
	<p class="help">{t('resume.help')}</p>
	<form onsubmit={doSave} novalidate>
		<label for="resume-pass">{t('resume.pass', { n: minPassphrase() })}</label>
		<input id="resume-pass" type="password" autocomplete="new-password" minlength={minPassphrase()} bind:value={passphrase} />
		<button type="submit" class="secondary" disabled={busy}><Icon name="lock" size={18} />{t('resume.save')}</button>
	</form>
	{#if message}<p role="status">{message}</p>{/if}
</details>

<style>
	.resume {
		max-width: 44rem;
		margin: 1.5rem auto 0;
		background: var(--surface);
		border: 1px solid var(--border);
		border-radius: var(--radius);
		padding: 0 1.1rem;
	}
	.resume[open] {
		padding-bottom: 1.1rem;
	}
	summary {
		display: flex;
		align-items: center;
		gap: 0.55rem;
		cursor: pointer;
		list-style: none;
		padding: 0.9rem 0;
		color: var(--text);
		font-weight: 600;
	}
	summary::-webkit-details-marker {
		display: none;
	}
	.chev {
		margin-left: auto;
		display: inline-flex;
		color: var(--muted);
		transition: transform 0.2s var(--ease);
	}
	.resume[open] .chev {
		transform: rotate(180deg);
	}
	form {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: 0.6rem;
	}
	label {
		display: block;
		width: 100%;
		margin: 0.2rem 0 -0.2rem;
		font-weight: 550;
	}
	input {
		flex: 1 1 14rem;
	}
	.help {
		color: var(--muted);
		font-size: 0.92rem;
		margin-top: 0;
	}
</style>
