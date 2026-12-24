import type { JSX } from "@solidjs/web";
import { createSignal, onSettled, type ParentComponent, Show } from "solid-js";
import { Tooltip } from "./Tooltip";

export type Props = {
  title: string;
  class?: JSX.ClassValue;
  /** Hide the icon from screen readers when the button already has a text label. */
  decorative?: boolean;
};

export const Icon: ParentComponent<Props> = (props) => {
  const [hoveredRect, setHoveredRect] = createSignal<DOMRect | null>(null);
  let icon: HTMLSpanElement | undefined;

  const show = () => {
    if (icon) setHoveredRect(icon.getBoundingClientRect());
  };
  const hide = () => setHoveredRect(null);

  // The tooltip also shows while the icon's button or link has keyboard focus; Escape hides it.
  onSettled(() => {
    const control = icon?.closest("button, a");
    const handleKeydown = (e: KeyboardEvent) => {
      if (e.key === "Escape" && hoveredRect()) hide();
    };
    const showOnKeyboardFocus = () => {
      if (control?.matches(":focus-visible")) show();
    };
    control?.addEventListener("focus", showOnKeyboardFocus);
    control?.addEventListener("blur", hide);
    document.addEventListener("keydown", handleKeydown);

    return () => {
      control?.removeEventListener("focus", showOnKeyboardFocus);
      control?.removeEventListener("blur", hide);
      document.removeEventListener("keydown", handleKeydown);
    };
  });

  return (
    <Show
      when={!props.decorative}
      fallback={
        <span class={["icon", props.class]} aria-hidden="true">
          {props.children}
        </span>
      }
    >
      <span
        ref={icon}
        class={["icon", props.class]}
        role="img"
        aria-label={props.title}
        onMouseEnter={show}
        onMouseLeave={hide}
      >
        {props.children}
      </span>
      <Show when={hoveredRect()}>
        {(rect) => <Tooltip text={props.title} anchor={rect()} />}
      </Show>
    </Show>
  );
};
