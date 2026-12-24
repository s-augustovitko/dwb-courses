import { describe, expect, it } from "vitest";
import type { PaymentConfig } from "~/models";
import { createCulqiProvider } from "./index";

const CONFIG: PaymentConfig = {
  provider: "culqi",
  publicKey: "pk_test",
  rsaId: "",
  rsaPublicKey: "",
  checkoutUrl: "https://culqi.example/checkout-js",
  threeDsUrl: "https://culqi.example/3ds",
};

describe("createCulqiProvider", () => {
  it.each([
    { name: "checkout script", want: CONFIG.checkoutUrl },
    { name: "3DS script", want: CONFIG.threeDsUrl },
  ])("prepare loads the $name from the payment config", async ({ want }) => {
    const controller = new AbortController();
    const prepared = createCulqiProvider(CONFIG).prepare(controller.signal);
    controller.abort();
    await expect(prepared).rejects.toThrow();

    const sources = [...document.head.querySelectorAll("script")].map(
      (script) => script.src,
    );
    expect(sources).toContain(want);
  });
});
