import { afterEach, describe, expect, it } from "vitest";
import { loadScript } from "./scripts";
import { PaymentError } from "./types";

const URL = "https://pay.example/sdk.js";

const scripts = () =>
  [...document.head.querySelectorAll("script")].filter(
    (script) => script.getAttribute("src") === URL,
  );

afterEach(() => {
  for (const script of scripts()) script.remove();
});

describe("loadScript", () => {
  it("adds the script once while it loads and resolves every caller", async () => {
    const first = loadScript(URL);
    const second = loadScript(URL);

    expect(scripts()).toHaveLength(1);
    scripts()[0].dispatchEvent(new Event("load"));

    await expect(Promise.all([first, second])).resolves.toEqual([
      undefined,
      undefined,
    ]);
  });

  it("resolves at once for a script that already loaded", async () => {
    const first = loadScript(URL);
    scripts()[0].dispatchEvent(new Event("load"));
    await first;

    await expect(loadScript(URL)).resolves.toBeUndefined();
    expect(scripts()).toHaveLength(1);
  });

  it("rejects, removes the script and tries again after a failure", async () => {
    const failed = loadScript(URL);
    scripts()[0].dispatchEvent(new Event("error"));

    await expect(failed).rejects.toBeInstanceOf(PaymentError);
    expect(scripts()).toHaveLength(0);

    const retry = loadScript(URL);
    expect(scripts()).toHaveLength(1);
    scripts()[0].dispatchEvent(new Event("load"));
    await expect(retry).resolves.toBeUndefined();
  });
});
