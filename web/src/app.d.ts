// See https://svelte.dev/docs/kit/types#app.d.ts
declare global {
	namespace App {}
	// Set by static/wasm_exec.js and cmd/wasm.
	// eslint-disable-next-line no-var
	var Go: new () => { importObject: WebAssembly.Imports; run(instance: WebAssembly.Instance): Promise<void> };
	// eslint-disable-next-line no-var
	var queApoios: { evaluate(json: string): string; meta(): string } | undefined;
}
export {};
