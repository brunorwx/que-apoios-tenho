<script lang="ts">
	import { i18n } from '#lib/i18n.svelte.ts';
</script>

<svelte:head><title>{i18n.lang === 'en' ? 'Privacy' : 'Privacidade'} — Que apoios tenho?</title></svelte:head>

{#if i18n.lang === 'en'}
	<article class="prose" lang="en">
		<h1>Privacy</h1>
		<p><strong>Your answers never leave your device.</strong></p>
		<ul>
			<li>The rules engine is downloaded once, like any other file of this site, and runs in your browser.</li>
			<li>We do not send your answers to any server, we do not store them and we use no cookies.</li>
			<li>We use no analytics, advertising or third-party services. The page only loads files from this site.</li>
			<li>Answers live only in this tab's memory. They disappear when you close it or press “Delete everything”.</li>
			<li>If you choose “Continue later”, your answers are encrypted on your device (AES-GCM, key derived from your passphrase with PBKDF2) and kept only in this browser. Without the passphrase they cannot be read. “Delete everything” also deletes them.</li>
		</ul>
		<p>Because we collect no personal data, there is no data to access, correct or delete under the GDPR. If you have questions, open an issue in the project repository.</p>
		<p>The hosting provider may log technical access data (such as IP addresses), as for any website; those logs never include your answers.</p>
	</article>
{:else}
<article class="prose">
	<h1>Privacidade</h1>
	<p><strong>As suas respostas nunca saem do seu dispositivo.</strong></p>
	<ul>
		<li>O motor de regras é descarregado uma vez, como qualquer outro ficheiro do site, e corre no seu browser.</li>
		<li>Não enviamos as respostas para nenhum servidor, não as guardamos e não usamos cookies.</li>
		<li>Não usamos ferramentas de estatística, publicidade ou serviços de terceiros. A página só carrega ficheiros deste site.</li>
		<li>As respostas ficam apenas na memória deste separador. Desaparecem quando o fecha ou quando carrega em «Apagar tudo».</li>
		<li>Se escolher «Continuar mais tarde», as respostas são cifradas no seu dispositivo (AES-GCM, chave derivada da sua palavra-passe com PBKDF2) e guardadas só neste browser. Sem a palavra-passe não podem ser lidas. «Apagar tudo» também as apaga.</li>
	</ul>
	<p>Como não recolhemos dados pessoais, não há dados para consultar, corrigir ou apagar ao abrigo do RGPD. Se tiver dúvidas, abra uma questão no repositório do projeto.</p>
	<p>O alojamento do site pode registar dados técnicos de acesso (como o endereço IP), como em qualquer site; esses registos não incluem as suas respostas.</p>
</article>
{/if}
