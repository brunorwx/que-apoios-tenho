<script lang="ts">
	// Opt-in, passphrase-encrypted save of the current answers on this device.
	import { answers } from '#lib/answers.svelte.ts';
	import { minPassphrase, save } from '#lib/resume.ts';

	let open = $state(false);
	let passphrase = $state('');
	let message = $state('');
	let busy = $state(false);

	async function doSave(e: SubmitEvent) {
		e.preventDefault();
		busy = true;
		try {
			await save($state.snapshot(answers), passphrase);
			message = 'Guardado, cifrado, só neste browser. Para continuar, use a mesma palavra-passe.';
			passphrase = '';
		} catch (err) {
			message = err instanceof Error ? err.message : String(err);
		} finally {
			busy = false;
		}
	}
</script>

<details class="resume no-print" bind:open>
	<summary>Continuar mais tarde neste dispositivo</summary>
	<p class="help">
		Opcional. As respostas são cifradas aqui com uma palavra-passe sua e guardadas só neste browser; não são enviadas para lado
		nenhum. Sem a palavra-passe ninguém as consegue ler, nem nós.
	</p>
	<form onsubmit={doSave} novalidate>
		<label for="resume-pass">Palavra-passe (mínimo {minPassphrase()} caracteres)</label>
		<input id="resume-pass" type="password" autocomplete="new-password" minlength={minPassphrase()} bind:value={passphrase} />
		<button type="submit" class="secondary" disabled={busy}>Guardar cifrado</button>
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
