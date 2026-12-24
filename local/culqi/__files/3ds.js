// Local stand-in for https://3ds.culqi.com: the challenge is a confirm dialog, and the
// result reaches the page as Culqi3DS's message event (values from Culqi's docs).
window.Culqi3DS = {
  generateDevice: async () => crypto.randomUUID(),
  initAuthentication() {
    setTimeout(() => {
      if (!window.confirm("Desafío 3DS (Culqi local): ¿autorizar el pago?")) {
        this.options?.closeModalAction?.();
        return;
      }
      const parameters3DS = {
        eci: "05",
        xid: "02010000755f8c81a4db4c848b8c23f6b0196cfd",
        cavv: "63617264696e616c636f6d6d6572636561757468",
        protocolVersion: "2.1.0",
        directoryServerTransactionId: "755f8c81-a4db-4c84-8b8c-23f6b0196cfd",
      };
      window.postMessage({ parameters3DS }, window.location.origin);
    });
  },
  reset() {},
};
