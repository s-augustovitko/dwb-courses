import type { JSX } from "@solidjs/web";
import { type Component, createSignal, Show } from "solid-js";
import { IconChevronDown, IconChevronUp } from "~/components/icons";

type Props = {
  title: string;
  children: JSX.Element;
  initialOpen?: boolean;
  onToggle?: (val: boolean) => void;
};

export const Accordion: Component<Props> = (props) => {
  const [open, setOpen] = createSignal(() => props.initialOpen ?? false);

  const toggle = () => {
    const val = !open();
    setOpen(val);
    props.onToggle?.(val);
  };

  return (
    <div class="block box">
      <h2 class="subtitle mb-0">
        <button
          type="button"
          class="is-flex is-justify-content-space-between is-align-items-center is-clickable w-full"
          aria-expanded={open() ? "true" : "false"}
          onClick={toggle}
        >
          {props.title}

          <Show
            when={open()}
            fallback={<IconChevronDown title="Expandir" decorative />}
          >
            <IconChevronUp title="Contraer" decorative />
          </Show>
        </button>
      </h2>

      <div class="mt-4" hidden={!open()}>
        {props.children}
      </div>
    </div>
  );
};
