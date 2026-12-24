import { PaymentError } from "./types";

function appendScript(url: string): HTMLScriptElement {
  const element = document.createElement("script");
  element.src = url;
  element.addEventListener(
    "load",
    () => {
      element.dataset.loaded = "true";
    },
    { once: true },
  );
  document.head.appendChild(element);
  return element;
}

/** Loads a script once; the URL must be trusted (a constant or API config, never user input). */
export function loadScript(url: string): Promise<void> {
  const element =
    [...document.scripts].find(
      (script) => script.getAttribute("src") === url,
    ) ?? appendScript(url);
  if (element.dataset.loaded) return Promise.resolve();

  return new Promise<void>((resolve, reject) => {
    element.addEventListener("load", () => resolve(), { once: true });
    element.addEventListener(
      "error",
      () => {
        element.remove();
        reject(new PaymentError("No se pudo cargar el servicio de pagos"));
      },
      { once: true },
    );
  });
}
