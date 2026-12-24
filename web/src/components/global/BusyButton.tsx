import type { JSX } from "@solidjs/web";
import type { Component } from "solid-js";

type Props = {
  type: "button" | "submit";
  class: JSX.ButtonHTMLAttributes<HTMLButtonElement>["class"];
  /** Work in progress: the button keeps its focus but ignores clicks and Enter. */
  busy: boolean;
  /** For reasons other than work in progress. */
  disabled?: boolean;
  /** The accessible name of a button without text. */
  label?: string;
  onClick?: () => void;
  children?: JSX.Element;
};

/** A button that is not `disabled` while busy, which would drop its keyboard focus. */
export const BusyButton: Component<Props> = (props) => (
  <button
    type={props.type}
    class={props.class}
    disabled={props.disabled}
    aria-label={props.label}
    aria-disabled={props.busy ? "true" : undefined}
    onClick={(event) => {
      if (props.busy) {
        event.preventDefault();
        return;
      }
      props.onClick?.();
    }}
  >
    {props.children}
  </button>
);
