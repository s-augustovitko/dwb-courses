import { useParams } from "@solidjs/router";
import QRCode from "qrcode";
import {
  type Component,
  createEffect,
  createMemo,
  createSignal,
  Match,
  Show,
  Switch,
} from "solid-js";
import { BackButton } from "~/components/layout";
import {
  cartBalance,
  cartSettled,
  fetchCart,
  fetchQr,
  PaymentPendingNotice,
} from "~/components/registration";
import {
  formatCents,
  isApiError,
  undefinedIfNotFound,
  usePageTitle,
} from "~/utils";

const QR_SIZE_PX = 256; // keep in sync with .qr-canvas in index.css
const LOGO_URL = "/dwb-logo.webp";
const LOGO_RATIO = 0.2; // level H recovers 30% of the code, so a 20% wide logo stays scannable
const LOGO_PAD_PX = 6;

function loadImage(url: string): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const image = new Image();
    image.onload = () => resolve(image);
    image.onerror = reject;
    image.src = url;
  });
}

async function drawQr(canvas: HTMLCanvasElement, content: string) {
  const scale = window.devicePixelRatio || 1;
  await QRCode.toCanvas(canvas, content, {
    width: QR_SIZE_PX * scale,
    errorCorrectionLevel: "H",
  });

  const context = canvas.getContext("2d");
  const logo = await loadImage(LOGO_URL).catch(() => null);
  if (!context || !logo) {
    return; // the QR code stays valid without the logo
  }

  const center = canvas.width / 2;
  const size = Math.round(canvas.width * LOGO_RATIO);
  const offset = center - size / 2;

  context.fillStyle = "#ffffff";
  context.beginPath();
  context.arc(center, center, size / 2 + LOGO_PAD_PX * scale, 0, 2 * Math.PI);
  context.fill();
  context.drawImage(logo, offset, offset, size, size);
}

const QrCanvas: Component<{ url: string }> = (props) => {
  const [canvas, setCanvas] = createSignal<HTMLCanvasElement>();
  const [failed, setFailed] = createSignal(false);
  createEffect(
    () => ({ element: canvas(), url: props.url }),
    ({ element, url }) => {
      if (element) drawQr(element, url).catch(() => setFailed(true));
    },
  );

  return (
    <Show
      when={!failed()}
      fallback={
        <p class="has-text-danger" role="alert">
          No se pudo mostrar el código QR. Recarga la página.
        </p>
      }
    >
      <canvas
        class="qr-canvas"
        ref={(element) => setCanvas(element)}
        role="img"
        aria-label="Código QR de tu inscripción"
      />
    </Show>
  );
};

/** A registration still in draft answers CONFLICT: it has no QR code yet. */
const undefinedIfNotConfirmed = (err: unknown) =>
  isApiError(err, "CONFLICT") ? undefined : undefinedIfNotFound(err);

const PublicQrView: Component = () => {
  const params = useParams<{ token: string }>();
  usePageTitle(() => "Tu código QR");

  const qr = createMemo(() =>
    fetchQr(params.token).catch(undefinedIfNotConfirmed),
  );
  const cart = createMemo(() =>
    fetchCart(params.token).catch(undefinedIfNotFound),
  );

  return (
    <div>
      <BackButton href={`/registrations/${params.token}`} />

      <div class="has-text-centered">
        <Show
          when={qr()}
          fallback={
            <p>
              No encontramos tu inscripción confirmada. Revisa el enlace o abre{" "}
              <a href={`/registrations/${params.token}`}>tu carrito</a>.
            </p>
          }
        >
          {(confirmed) => (
            <>
              <h1 class="title">Tu inscripción está confirmada</h1>
              <p class="subtitle">Aquí está tu código QR</p>
              <QrCanvas url={confirmed().qrUrl} />

              <Show when={cart()}>
                {(current) => (
                  <Switch
                    fallback={
                      <>
                        <p class="mt-4">
                          Muestra este código al pagar en persona.
                        </p>
                        <p class="title is-4 mt-2">
                          Saldo:{" "}
                          {formatCents(
                            current().currencyCode,
                            cartBalance(current()),
                          )}
                        </p>
                      </>
                    }
                  >
                    <Match when={cartSettled(current())}>
                      <p class="mt-4">
                        Pago recibido. Muestra este código en el ingreso para
                        validar tu inscripción.
                      </p>
                    </Match>
                    <Match when={current().paymentPending}>
                      <PaymentPendingNotice cart={current()} />
                    </Match>
                  </Switch>
                )}
              </Show>
            </>
          )}
        </Show>
      </div>
    </div>
  );
};

export default PublicQrView;
