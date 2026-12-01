// Loads web/static/engine.wasm in Node exactly as the browser does and runs
// one evaluation. Usage: node scripts/wasm-smoke.mjs
import { readFile } from "node:fs/promises";
import { fileURLToPath } from "node:url";
import path from "node:path";

const root = path.join(path.dirname(fileURLToPath(import.meta.url)), "..", "web", "static");
await import(path.join(root, "wasm_exec.js"));
const go = new globalThis.Go();
const { instance } = await WebAssembly.instantiate(await readFile(path.join(root, "engine.wasm")), go.importObject);
go.run(instance);

const meta = JSON.parse(globalThis.queApoios.meta());
if (meta.municipalities.length !== 308) throw new Error(`municipalities: ${meta.municipalities.length}`);

const household = {
  year: 2026,
  adults: [{ age_on_31_dec: 25, income_cat_a: "20000", prior_years_with_ab_income: 0 }],
  housing: { tenure: "buying", purchase: { price: "300000", first_own_permanent_home: true } },
};
const resp = JSON.parse(globalThis.queApoios.evaluate(JSON.stringify(household)));
if (resp.error) throw new Error(resp.error);
const imt = resp.results.find((r) => r.rule_id === "imt_jovem");
if (imt.estimate_eur.max !== "12941.96") throw new Error(`imt_jovem max ${imt.estimate_eur.max}`);
const bad = JSON.parse(globalThis.queApoios.evaluate("{"));
if (!bad.error) throw new Error("expected an error for invalid JSON");
console.log(`wasm smoke ok: ${resp.results.length} rules, IMT jovem ${imt.estimate_eur.max} €`);
process.exit(0);
