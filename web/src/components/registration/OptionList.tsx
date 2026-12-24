import { Field, type FormStore, getInput } from "@formisch/solid/v2";
import dayjs from "dayjs";
import { type Component, createMemo, Show } from "solid-js";
import { Select, SwitchGroup } from "~/components/global";
import type { PublicOption } from "~/models";
import { formatDateTime, toggleValue } from "~/utils";
import { isPriced, toSwitchOption } from "./pricing";
import type { SelectionSchema } from "./validation";

export type Mode = "NONE" | "ALL" | "DAY" | "EACH";

const dayKey = (option: PublicOption) =>
  dayjs(option.date).format("YYYY-MM-DD");

/** The ids a mode selects among the options priced in the currency; undefined when the person
 * picks them one by one. */
export function idsForMode(
  mode: string,
  days: string[],
  options: PublicOption[],
  currencyCode: string,
): string[] | undefined {
  const priced = options.filter((option) => isPriced(option, currencyCode));
  switch (mode) {
    case "ALL":
      return priced.map((option) => option.id);
    case "DAY":
      return priced
        .filter((option) => days.includes(dayKey(option)))
        .map((option) => option.id);
    case "EACH":
      return undefined;
    default:
      return [];
  }
}

/** The local days with options priced in the currency, in calendar order (the options follow
 * the admin's order). */
export function dayOptions(options: PublicOption[], currencyCode: string) {
  const priced = options.filter((option) => isPriced(option, currencyCode));
  return [...new Set(priced.map(dayKey))].sort().map((key) => {
    const sessions = priced.filter((option) => dayKey(option) === key);
    return {
      value: key,
      label: formatDateTime(sessions[0].date, "LL"),
      subtitle: `${sessions.length} ${sessions.length === 1 ? "sesión" : "sesiones"}`,
    };
  });
}

const MODE_PLACEHOLDER = { value: "", label: "Seleccione...", disabled: true };

/** Picks sessions or meals: all of them, none, by day or one by one. */
export const OptionList: Component<{
  of: FormStore<SelectionSchema>;
  name: "sessionIds" | "mealIds";
  modeName: "sessionMode" | "mealMode";
  label: string;
  modes: { value: Mode; label: string }[];
  withTime: boolean;
  options: PublicOption[];
  chosen: string[];
  days: string[];
  currencyCode: string;
  error?: string;
  /** Whether the list's field was edited, which reveals its error. */
  edited: boolean;
  onModeChange: (mode: string) => void;
  onDaysChange: (days: string[]) => void;
  onChange: (ids: string[]) => void;
}> = (props) => {
  const mode = () => getInput(props.of, { path: [props.modeName] }) ?? "";

  const switches = createMemo(() =>
    props.options.map((option) =>
      toSwitchOption(option, props.currencyCode, props.withTime),
    ),
  );

  const dayChoices = createMemo(() =>
    dayOptions(props.options, props.currencyCode),
  );

  return (
    <>
      <Field of={props.of} path={[props.modeName]}>
        {(field) => (
          <Select
            {...field.props}
            value={field.input}
            error={
              field.errors?.[0] ||
              (mode() === "NONE" || mode() === "ALL" ? props.error : undefined)
            }
            edited={field.isEdited}
            submitted={props.of.isSubmitted}
            required
            label={props.label}
            options={[MODE_PLACEHOLDER, ...props.modes]}
            onChange={(event) => {
              field.props.onChange(event);
              props.onModeChange(event.currentTarget.value);
            }}
          />
        )}
      </Field>

      <Show when={mode() === "DAY"}>
        <SwitchGroup
          name={`${props.name}Days`}
          label="Días"
          error={props.error}
          edited={props.edited}
          submitted={props.of.isSubmitted}
          value={props.days}
          options={dayChoices()}
          onChange={(e) =>
            props.onDaysChange(toggleValue(props.days, e.currentTarget))
          }
        />
      </Show>

      <Show when={mode() === "EACH"}>
        <SwitchGroup
          name={props.name}
          label={props.label}
          error={props.error}
          edited={props.edited}
          submitted={props.of.isSubmitted}
          value={props.chosen}
          options={switches()}
          onChange={(e) =>
            props.onChange(toggleValue(props.chosen, e.currentTarget))
          }
        />
      </Show>
    </>
  );
};
