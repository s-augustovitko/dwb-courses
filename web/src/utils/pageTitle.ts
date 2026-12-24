import { createEffect } from "solid-js";
import { SITE_NAME } from "./constants";

/** Names the browser tab after the shown page, so each screen has its own title. */
export function usePageTitle(title: () => string) {
  createEffect(title, (value) => {
    document.title = value ? `${value} | ${SITE_NAME}` : SITE_NAME;
  });
}
