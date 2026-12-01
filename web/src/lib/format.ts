import type { Range } from './types.ts';
import { i18n } from './i18n.svelte.ts';

// Euros are always written the Portuguese way ("1 234 €"), in both languages.
// useGrouping 'always': pt-PT otherwise drops the separator for 4-digit numbers.
const eur = new Intl.NumberFormat('pt-PT', { style: 'currency', currency: 'EUR', maximumFractionDigits: 0, useGrouping: 'always' });
const eurCents = new Intl.NumberFormat('pt-PT', { style: 'currency', currency: 'EUR', minimumFractionDigits: 2, useGrouping: 'always' });

export function formatEUR(v: string | number, cents = false): string {
	const n = typeof v === 'string' ? Number(v) : v;
	return (cents ? eurCents : eur).format(n);
}

/** "1 234 €" or "270 € a 1 530 €"; whole euros unless the range is exact to the cent. */
export function formatRange(r: Range): string {
	const cents = !Number.isInteger(Number(r.min)) || !Number.isInteger(Number(r.max));
	if (Number(r.min) === Number(r.max)) return formatEUR(r.min, cents);
	const to = i18n.lang === 'en' ? 'to' : 'a';
	return `${formatEUR(r.min, cents)} ${to} ${formatEUR(r.max, cents)}`;
}

export function formatDate(iso: string): string {
	const [y, m, d] = iso.split('-');
	return `${d}/${m}/${y}`;
}
