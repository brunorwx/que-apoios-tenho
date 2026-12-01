<script lang="ts">
	// Inline glossary term: a button that reveals a short plain-language definition.
	import { glossary, glossaryEn, type GlossaryKey } from '#lib/glossary.ts';
	import { i18n } from '#lib/i18n.svelte.ts';

	let { term, label }: { term: GlossaryKey; label?: string } = $props();
	let open = $state(false);
	const id = $props.id();
	const entry = $derived(i18n.lang === 'en' ? glossaryEn[term] : glossary[term]);
</script>

<span class="term">
	<button type="button" class="term-btn" aria-expanded={open} aria-controls={id} onclick={() => (open = !open)}>
		{label ?? entry.short}<span aria-hidden="true">ⓘ</span>
	</button>
	{#if open}
		<span class="term-def" id={id} role="note">{entry.text}</span>
	{/if}
</span>

<style>
	.term-btn {
		background: none;
		border: 0;
		padding: 0;
		font: inherit;
		color: var(--accent);
		text-decoration: underline dotted;
		text-underline-offset: 3px;
		cursor: help;
	}
	.term-btn span {
		margin-left: 0.15em;
		font-size: 0.85em;
	}
	.term-def {
		display: block;
		margin: 0.35rem 0;
		padding: 0.5rem 0.75rem;
		border-left: 3px solid var(--accent);
		background: var(--surface-2);
		color: var(--text);
		font-size: 0.92rem;
	}
</style>
