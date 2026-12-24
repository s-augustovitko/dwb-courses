import { afterEach, describe, expect, it, vi } from "vitest";
import { NOT_LOADED } from "./errors";
import { loadThreeDS, runAuthentication } from "./threeds";

// jsdom never fetches scripts.
vi.mock(import("../scripts"), () => ({
  loadScript: () => Promise.resolve(),
}));

const CONFIG = {
  publicKey: "pk_test",
  threeDsUrl: "https://culqi.example/3ds",
};
const DEVICE_ID = "3f2b1c4d-5e6f-4a7b-8c9d-0e1f2a3b4c5d";
const REQUEST = {
  tokenId: "tkn",
  amountCents: 5000,
  currencyCode: "PEN",
  email: "ana@example.com",
};
const PARAMETERS = { eci: "05", cavv: "c", protocolVersion: "2.2.0" };
const AUTH_FAILED = "No se pudo autenticar la tarjeta";

function stubThreeDS(deviceId: string | null = DEVICE_ID) {
  const api = {
    publicKey: "",
    settings: undefined as unknown,
    options: undefined as unknown,
    generateDevice: () => Promise.resolve(deviceId),
    initAuthentication: vi.fn(),
    reset: vi.fn(),
  };
  window.Culqi3DS = api;
  return api;
}

const post = (data: unknown, origin = window.location.origin) =>
  window.dispatchEvent(new MessageEvent("message", { data, origin }));

const signal = () => new AbortController().signal;

afterEach(() => {
  delete window.Culqi3DS;
});

describe("loadThreeDS", () => {
  it("sets the public key and returns the device id", async () => {
    const api = stubThreeDS();

    await expect(loadThreeDS(CONFIG)).resolves.toBe(DEVICE_ID);
    expect(api.publicKey).toBe("pk_test");
  });

  it.each([
    { name: "no device id", deviceId: null },
    { name: "an empty device id", deviceId: "" },
    { name: "a device id that is not a UUID v4", deviceId: "device" },
  ])("says the service is unavailable with $name", async ({ deviceId }) => {
    stubThreeDS(deviceId);

    await expect(loadThreeDS(CONFIG)).rejects.toThrow(NOT_LOADED);
  });

  it("says the service is unavailable when the script sets nothing", async () => {
    await expect(loadThreeDS(CONFIG)).rejects.toThrow(NOT_LOADED);
  });
});

describe("runAuthentication", () => {
  it.each([
    {
      name: "the required parameters",
      parameters: PARAMETERS,
      want: PARAMETERS,
    },
    {
      name: "the optional ones it has",
      parameters: {
        ...PARAMETERS,
        xid: "x",
        directoryServerTransactionId: "",
        other: "y",
      },
      want: { ...PARAMETERS, xid: "x" },
    },
  ])("returns $name", async ({ parameters, want }) => {
    const api = stubThreeDS();
    const authentication = runAuthentication(REQUEST, signal());

    post({ parameters3DS: parameters });

    await expect(authentication).resolves.toEqual(want);
    expect(api.initAuthentication).toHaveBeenCalledWith("tkn");
  });

  it.each([
    { name: "an error", data: { error: "x" } },
    { name: "no parameters", data: { parameters3DS: null } },
    {
      name: "a missing required parameter",
      data: { parameters3DS: { ...PARAMETERS, cavv: "" } },
    },
  ])("fails when Culqi answers with $name", async ({ data }) => {
    stubThreeDS();
    const authentication = runAuthentication(REQUEST, signal());

    post(data);

    await expect(authentication).rejects.toThrow(AUTH_FAILED);
  });

  it.each([
    {
      name: "from another origin",
      data: { error: "x" },
      origin: "https://evil.example",
    },
    { name: "without data", data: null, origin: undefined },
    { name: "of another kind", data: { hello: 1 }, origin: undefined },
  ])("ignores messages $name", async ({ data, origin }) => {
    stubThreeDS();
    const authentication = runAuthentication(REQUEST, signal());

    post(data, origin);
    post({ parameters3DS: PARAMETERS });

    await expect(authentication).resolves.toEqual(PARAMETERS);
  });

  it("never gives Culqi the page's URL, which holds the token", async () => {
    const api = stubThreeDS();
    const authentication = runAuthentication(REQUEST, signal());
    post({ parameters3DS: PARAMETERS });
    await authentication;

    expect(api.settings).toEqual({
      charge: {
        totalAmount: 5000,
        currency: "PEN",
        returnUrl: window.location.origin,
      },
      card: { email: "ana@example.com" },
    });
  });

  it("stops when the person closes the bank's window", async () => {
    const api = stubThreeDS();
    const authentication = runAuthentication(REQUEST, signal());

    (api.options as { closeModalAction: () => void }).closeModalAction();

    await expect(authentication).rejects.toThrow("Autenticación cancelada");
  });

  it("stops when the payment is cancelled", async () => {
    stubThreeDS();
    const controller = new AbortController();
    const authentication = runAuthentication(REQUEST, controller.signal);

    controller.abort();

    await expect(authentication).rejects.toMatchObject({ name: "AbortError" });
  });

  it("fails when Culqi cannot start", async () => {
    stubThreeDS().initAuthentication.mockImplementation(() => {
      throw new Error("boom");
    });

    await expect(runAuthentication(REQUEST, signal())).rejects.toThrow(
      AUTH_FAILED,
    );
  });

  it("says the service is unavailable when the script did not load", async () => {
    await expect(runAuthentication(REQUEST, signal())).rejects.toThrow(
      NOT_LOADED,
    );
  });
});
