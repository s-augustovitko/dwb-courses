// Local stand-in for https://js.culqi.com/checkout-js. Only the cards in
// docs/local-payments.md work; the token prefix tells the fake API what to answer.
const CARDS = {
  "4111111111111111": "ok",
  "4000000000003220": "3ds",
  "4000000000000002": "dcl",
};

window.CulqiCheckout = class {
  open() {
    const card = window.prompt("Tarjeta de prueba (docs/local-payments.md)", "4111 1111 1111 1111");
    const kind = card === null ? undefined : CARDS[card.replaceAll(" ", "")];
    if (card === null) {
      this.error = { user_message: "Pago cancelado" };
    } else if (kind === undefined) {
      this.error = { user_message: "Usa una de las tarjetas de prueba de docs/local-payments.md" };
    } else {
      const random = Array.from(crypto.getRandomValues(new Uint8Array(16 - kind.length)), (b) => (b % 36).toString(36)).join("");
      this.token = { id: `tkn_live_${kind}${random}`, email: "pagador@example.com" };
    }
    setTimeout(() => this.culqi());
  }

  close() {}
};
