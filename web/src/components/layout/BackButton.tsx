import { type Component, Show } from "solid-js";
import { IconChevronLeft } from "~/components/icons";

type Props = {
  href: string;
  /** Replaces the navigation, e.g. to step back within the same page. */
  onSelect?: () => void;
  state?: unknown;
  iconOnly?: boolean;
};

export const BackButton: Component<Props> = (props) => (
  <a
    href={props.href}
    state={props.state === undefined ? undefined : JSON.stringify(props.state)}
    class={[
      "button is-text",
      { "is-small mb-4": !props.iconOnly, "mr-4": props.iconOnly },
    ]}
    onClick={(e) => {
      if (!props.onSelect) return;
      e.preventDefault();
      props.onSelect();
    }}
  >
    <Show
      when={props.iconOnly}
      fallback={
        <>
          <IconChevronLeft title="Volver" decorative />
          <span>Volver</span>
        </>
      }
    >
      <IconChevronLeft title="Volver" class="is-size-5" />
    </Show>
  </a>
);
