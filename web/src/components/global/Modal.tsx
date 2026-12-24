import type { JSX } from "@solidjs/web";
import {
  type Component,
  children,
  createUniqueId,
  onSettled,
  Show,
} from "solid-js";
import { BusyButton } from "./BusyButton";

type Props = {
  open: boolean;
  title: string;
  onClose: () => void;
  /** While true (e.g. submitting) the modal ignores Escape, the backdrop and the close button. */
  loading?: boolean;
  footer?: JSX.Element;
  children: JSX.Element;
};

export const Modal: Component<Props> = (props) => (
  <Show when={props.open}>
    <OpenModal {...props} />
  </Show>
);

// Toasts stay outside the inert background: a failed save must still be announced and dismissable.
const KEEP_INTERACTIVE = ".toast-container";

/** Makes everything but the element, its ancestors and the toasts inert; returns the undo. */
function inertBackground(element: Element): () => void {
  const made: Element[] = [];
  for (
    let node = element;
    node.parentElement && node !== document.body;
    node = node.parentElement
  ) {
    for (const sibling of node.parentElement.children) {
      if (sibling === node || sibling.hasAttribute("inert")) continue;
      if (sibling.matches(KEEP_INTERACTIVE)) continue;
      sibling.setAttribute("inert", "");
      made.push(sibling);
    }
  }
  return () => {
    for (const sibling of made) sibling.removeAttribute("inert");
  };
}

const FOCUSABLE = [
  "a[href]",
  "button:not([disabled])",
  "input:not([disabled]):not([type=hidden])",
  "select:not([disabled])",
  "textarea:not([disabled])",
  "[tabindex]:not([tabindex='-1'])",
].join(", ");

/** Wraps Tab and Shift+Tab inside the dialog; inert alone lets focus leave for the browser's UI. */
function trapTab(event: KeyboardEvent, dialog: HTMLElement) {
  const focusables = [
    ...dialog.querySelectorAll<HTMLElement>(FOCUSABLE),
  ].filter((element) => !element.closest("[hidden]"));
  const first = focusables.at(0);
  const last = focusables.at(-1);
  if (!first || !last) {
    event.preventDefault();
    return;
  }
  const active = document.activeElement;
  if (event.shiftKey && (active === first || active === dialog)) {
    event.preventDefault();
    last.focus();
  } else if (!event.shiftKey && active === last) {
    event.preventDefault();
    first.focus();
  }
}

const OpenModal: Component<Props> = (props) => {
  const titleId = createUniqueId();
  // Resolved once: reading the footer prop twice would create its elements twice.
  const footer = children(() => props.footer);
  let modal: HTMLDivElement | undefined;
  let card: HTMLDivElement | undefined;

  const close = () => {
    if (!props.loading) props.onClose();
  };

  onSettled(() => {
    document.documentElement.classList.add("is-clipped");
    const opener = document.activeElement;

    // Skip an Escape that an open picker already handled (defaultPrevented).
    const handleKeydown = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !e.defaultPrevented) close();
      if (e.key === "Tab" && card) trapTab(e, card);
    };
    document.addEventListener("keydown", handleKeydown);
    // Nothing behind the dialog can take focus or be read while it is open.
    const restoreBackground = modal ? inertBackground(modal) : undefined;

    card?.focus();

    return () => {
      document.removeEventListener("keydown", handleKeydown);
      restoreBackground?.();
      document.documentElement.classList.remove("is-clipped");
      if (opener instanceof HTMLElement && opener.isConnected) opener.focus();
    };
  });

  return (
    <div ref={modal} class="modal is-active">
      {/* biome-ignore lint/a11y/noStaticElementInteractions: Escape and the close button cover keyboard users. */}
      <div class="modal-background" onClick={close} />

      <div
        ref={card}
        class="modal-card"
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        tabindex="-1"
      >
        <header class="modal-card-head">
          <p class="modal-card-title" id={titleId}>
            {props.title}
          </p>
          <BusyButton
            type="button"
            class="delete"
            label="Cerrar"
            busy={Boolean(props.loading)}
            onClick={close}
          />
        </header>

        <section class="modal-card-body">{props.children}</section>

        <Show when={footer()}>
          <footer class="modal-card-foot">{footer()}</footer>
        </Show>
      </div>
    </div>
  );
};
