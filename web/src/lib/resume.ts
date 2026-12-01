// Optional "continuar mais tarde": the answers are encrypted on this device
// with a passphrase the user chooses (PBKDF2-SHA-256 → AES-GCM-256) and only
// the ciphertext is kept in this browser's localStorage. Nothing is sent
// anywhere; without the passphrase the data cannot be read.
import type { Answers } from './answers.svelte.ts';

const KEY = 'que-apoios-tenho.resume.v1';
const ITERATIONS = 310_000; // OWASP 2023 recommendation for PBKDF2-SHA256
const MIN_PASSPHRASE = 8;

interface Blob {
	v: 1;
	salt: string;
	iv: string;
	ct: string;
	savedAt: string;
}

const enc = new TextEncoder();
const b64 = (u: Uint8Array) => btoa(String.fromCharCode(...u));
const unb64 = (s: string): Uint8Array<ArrayBuffer> => Uint8Array.from(atob(s), (c) => c.charCodeAt(0));

async function deriveKey(passphrase: string, salt: Uint8Array<ArrayBuffer>): Promise<CryptoKey> {
	const base = await crypto.subtle.importKey('raw', enc.encode(passphrase), 'PBKDF2', false, ['deriveKey']);
	return crypto.subtle.deriveKey(
		{ name: 'PBKDF2', salt, iterations: ITERATIONS, hash: 'SHA-256' },
		base,
		{ name: 'AES-GCM', length: 256 },
		false,
		['encrypt', 'decrypt']
	);
}

function storage(): Storage | undefined {
	try {
		return globalThis.localStorage;
	} catch {
		return undefined;
	}
}

export function minPassphrase(): number {
	return MIN_PASSPHRASE;
}

export function hasSaved(): string | undefined {
	try {
		const raw = storage()?.getItem(KEY);
		return raw ? (JSON.parse(raw) as Blob).savedAt : undefined;
	} catch {
		return undefined;
	}
}

export async function save(answers: Answers, passphrase: string): Promise<void> {
	if (passphrase.length < MIN_PASSPHRASE) throw new Error(`A palavra-passe tem de ter pelo menos ${MIN_PASSPHRASE} caracteres.`);
	const salt = crypto.getRandomValues(new Uint8Array(16));
	const iv = crypto.getRandomValues(new Uint8Array(12));
	const key = await deriveKey(passphrase, salt);
	const ct = new Uint8Array(await crypto.subtle.encrypt({ name: 'AES-GCM', iv }, key, enc.encode(JSON.stringify(answers))));
	const blob: Blob = { v: 1, salt: b64(salt), iv: b64(iv), ct: b64(ct), savedAt: new Date().toISOString() };
	const s = storage();
	if (!s) throw new Error('Este browser não permite guardar dados localmente.');
	s.setItem(KEY, JSON.stringify(blob));
}

export async function load(passphrase: string): Promise<Answers> {
	const raw = storage()?.getItem(KEY);
	if (!raw) throw new Error('Não há respostas guardadas neste browser.');
	const blob = JSON.parse(raw) as Blob;
	const key = await deriveKey(passphrase, unb64(blob.salt));
	try {
		const pt = await crypto.subtle.decrypt({ name: 'AES-GCM', iv: unb64(blob.iv) }, key, unb64(blob.ct));
		return JSON.parse(new TextDecoder().decode(pt)) as Answers;
	} catch {
		throw new Error('Palavra-passe errada.');
	}
}

export function forget(): void {
	try {
		storage()?.removeItem(KEY);
	} catch {
		/* storage unavailable: nothing to remove */
	}
}
