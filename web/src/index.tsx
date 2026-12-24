import "./index.css";
import { render } from "@solidjs/web";
import * as v from "valibot";

import App from "./App";
import { reloadOnStaleChunk } from "./utils";

// Fallback for valibot rules without a message; English defaults must never reach users.
v.setGlobalMessage("Valor inválido");
// Formisch takes no parse config: stop at a field's first issue and run cross-field checks only
// once every field is valid.
v.setGlobalConfig({ abortPipeEarly: true });

window.addEventListener("vite:preloadError", reloadOnStaleChunk);

// biome-ignore lint/style/noNonNullAssertion: index.html always defines #root.
render(() => <App />, document.getElementById("root")!);
