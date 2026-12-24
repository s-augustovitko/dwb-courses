import { render, screen } from "@solidjs/testing-library";
import type { JSX } from "@solidjs/web";
import { describe, expect, it } from "vitest";
import { DatePicker } from "./DatePicker";
import type { FieldErrorProps } from "./fieldError";
import { Input } from "./Input";
import { MultiSelect } from "./MultiSelect";
import { RadioGroup } from "./RadioGroup";
import { Select } from "./Select";
import { Switch } from "./Switch";
import { SwitchGroup } from "./SwitchGroup";
import { TextArea } from "./TextArea";

type Shown = FieldErrorProps & { hint?: string };

const OPTIONS = [
  { value: "a", label: "Uno" },
  { value: "b", label: "Dos" },
];

const INPUTS: {
  name: string;
  role: string;
  render: (props: Shown) => JSX.Element;
}[] = [
  {
    name: "Input",
    role: "textbox",
    render: (props) => <Input name="f" label="Campo" {...props} />,
  },
  {
    name: "TextArea",
    role: "textbox",
    render: (props) => <TextArea name="f" label="Campo" {...props} />,
  },
  {
    name: "Select",
    role: "combobox",
    render: (props) => (
      <Select name="f" label="Campo" options={OPTIONS} {...props} />
    ),
  },
  {
    name: "Switch",
    role: "checkbox",
    render: (props) => <Switch name="f" label="Campo" {...props} />,
  },
  {
    name: "DatePicker",
    role: "textbox",
    render: (props) => <DatePicker name="f" label="Campo" {...props} />,
  },
  {
    name: "MultiSelect",
    role: "button",
    render: (props) => (
      <MultiSelect name="f" label="Campo" options={OPTIONS} {...props} />
    ),
  },
  {
    name: "RadioGroup",
    role: "group",
    render: (props) => (
      <RadioGroup name="f" label="Campo" options={OPTIONS} {...props} />
    ),
  },
  {
    name: "SwitchGroup",
    role: "group",
    render: (props) => (
      <SwitchGroup name="f" label="Campo" options={OPTIONS} {...props} />
    ),
  },
];

describe("shared inputs", () => {
  it.each(INPUTS)(
    "$name ties its shown error to the control, as error message and description",
    (input) => {
      render(() => input.render({ error: "Valor inválido", submitted: true }));

      const control = screen.getByRole(input.role, { name: /^Campo/ });
      expect(control).toHaveAccessibleErrorMessage("Valor inválido");
      expect(control).toHaveAccessibleDescription("Valor inválido");
    },
  );

  it.each(INPUTS)("$name describes the control with its hint", (input) => {
    render(() => input.render({ hint: "Una ayuda" }));

    const control = screen.getByRole(input.role, { name: /^Campo/ });
    expect(control).toHaveAttribute("aria-invalid", "false");
    expect(control).toHaveAccessibleDescription("Una ayuda");
  });
});
