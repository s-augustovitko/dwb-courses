import { useLocation } from "@solidjs/router";
import type { JSX } from "@solidjs/web";
import { type Component, createEffect, type ParentComponent } from "solid-js";

const MAIN_ID = "contenido";

/** Moves focus to the main landmark, as after a navigation. */
export const focusMain = () =>
  document.getElementById(MAIN_ID)?.focus({ preventScroll: true });

/** The page's main landmark; focus moves to it after each navigation, as on a full page load. */
export const MainContent: ParentComponent<{ class?: JSX.ClassValue }> = (
  props,
) => {
  const location = useLocation();
  createEffect(() => location.pathname, focusMain, { defer: true });

  return (
    <main id={MAIN_ID} class={props.class} tabindex="-1">
      {props.children}
    </main>
  );
};

/** First focusable element of a page with navigation; shows only while focused. */
export const SkipLink: Component = () => (
  // target opts the link out of the router, which would mark it aria-current="page".
  <a
    href={`#${MAIN_ID}`}
    target="_self"
    class="skip-link button is-primary"
    onClick={(e) => {
      e.preventDefault();
      focusMain();
    }}
  >
    Saltar al contenido
  </a>
);
