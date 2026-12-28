# Local payments

`make run` never calls Culqi. A WireMock container (`local/culqi`) answers the API's Culqi calls,
and https://culqi.localhost:3000 serves stand-ins for Culqi's checkout and 3DS scripts. In
`env/local.env`, `CULQI_RSA_PUBLIC_KEY` must be a valid RSA public key (`env/example.env` says how
to generate one); any other `CULQI_*` values work. The browser must trust Caddy's local root CA
(`local/caddy_data/caddy/pki/authorities/local/root.crt`), or the scripts fail to load.

The checkout asks for a card number (spaces allowed) and nothing else: no expiry, CVV or email.
Only these three cards work; any other number is rejected in the checkout.

| Card | What happens |
|---|---|
| `4111 1111 1111 1111` | Paid at once. |
| `4000 0000 0000 3220` | Asks for 3DS: a confirm dialog accepts it (then paid) or cancels the payment. |
| `4000 0000 0000 0002` | Declined: the API answers like a Culqi `card_error` and the page shows "Tu tarjeta fue rechazada. Intenta con otra tarjeta." |

The stand-in checkout encodes the card in the token (`tkn_live_ok…`, `tkn_live_3ds…`,
`tkn_live_dcl…`), and the stubs in `local/culqi/mappings/` answer by that prefix.
