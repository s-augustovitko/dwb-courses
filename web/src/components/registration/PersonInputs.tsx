import type { Component, ComponentProps } from "solid-js";
import { Input } from "~/components/global";

// Writes the digits back too: when they equal the field value the input would not re-render.
export const DigitsInput: Component<ComponentProps<typeof Input>> = (props) => (
  <Input
    {...props}
    inputmode="numeric"
    onInput={(event) => {
      event.currentTarget.value = event.currentTarget.value.replace(/\D/g, "");
      props.onInput?.(event);
    }}
  />
);

// Uppercases the document as it is typed, like the server stores it.
export const UppercaseInput: Component<ComponentProps<typeof Input>> = (
  props,
) => (
  <Input
    {...props}
    onInput={(event) => {
      const upper = event.currentTarget.value.toUpperCase();
      if (upper !== event.currentTarget.value) {
        event.currentTarget.value = upper;
      }
      props.onInput?.(event);
    }}
  />
);
