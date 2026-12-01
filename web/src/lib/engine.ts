// Loads the Go rules engine (WASM) from this site's own static files and calls
// it locally. Answers are passed to WASM in memory: nothing is sent anywhere.
import { asset } from '$app/paths';
import type { EngineMeta, EngineResponse } from './types.ts';

let ready: Promise<void> | undefined;

function loadScript(src: string): Promise<void> {
	return new Promise((resolve, reject) => {
		const s = document.createElement('script');
		s.src = src;
		s.onload = () => resolve();
		s.onerror = () => reject(new Error(`Não foi possível carregar ${src}`));
		document.head.append(s);
	});
}

export function loadEngine(): Promise<void> {
	ready ??= (async () => {
		if (!globalThis.Go) await loadScript(asset('wasm_exec.js'));
		const go = new globalThis.Go();
		const { instance } = await WebAssembly.instantiateStreaming(fetch(asset('engine.wasm')), go.importObject);
		void go.run(instance);
		if (!globalThis.queApoios) throw new Error('Motor de regras indisponível');
	})();
	return ready;
}

export async function meta(): Promise<EngineMeta> {
	await loadEngine();
	return JSON.parse(globalThis.queApoios!.meta());
}

export async function evaluate(household: unknown): Promise<EngineResponse> {
	await loadEngine();
	const out = JSON.parse(globalThis.queApoios!.evaluate(JSON.stringify(household)));
	if (out.error) throw new Error(out.error);
	return out as EngineResponse;
}
