import { createForm, Field, Form } from "@formisch/solid/v2";
import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import * as v from "valibot";
import { describe, expect, it, vi } from "vitest";
import { toBackendDateTime } from "~/utils";
import { DatePicker } from "./DatePicker";

describe("DatePicker", () => {
  it.each([
    {
      name: "below the input",
      viewport: { width: 1024, height: 800 },
      menuHeight: 0,
      want: { top: "140px", left: "60px", "max-height": "" },
    },
    {
      name: "above the input near the bottom",
      viewport: { width: 1024, height: 200 },
      menuHeight: 90,
      want: { top: "10px", left: "60px", "max-height": "" },
    },
    {
      name: "scrolling below when it fits on neither side",
      viewport: { width: 1024, height: 300 },
      menuHeight: 400,
      want: { top: "140px", left: "60px", "max-height": "152px" },
    },
    {
      name: "left of a classic scrollbar",
      viewport: { width: 360, height: 800 },
      menuHeight: 0,
      want: { top: "140px", left: "48px", "max-height": "" },
    },
  ])(
    "floats the calendar over its container, so a modal cannot clip it: $name",
    async ({ viewport, menuHeight, want }) => {
      // jsdom has no layout: the input sits at 100–140px, 60px from the left; the calendar is
      // 304px wide. The viewport is the root's client box, which excludes scrollbars.
      vi.spyOn(HTMLElement.prototype, "getBoundingClientRect").mockReturnValue(
        new DOMRect(60, 100, 200, 40),
      );
      vi.spyOn(Element.prototype, "clientWidth", "get").mockReturnValue(
        viewport.width,
      );
      vi.spyOn(Element.prototype, "clientHeight", "get").mockReturnValue(
        viewport.height,
      );
      vi.spyOn(Element.prototype, "scrollHeight", "get").mockReturnValue(
        menuHeight,
      );
      vi.spyOn(HTMLElement.prototype, "offsetWidth", "get").mockReturnValue(
        304,
      );
      render(() => <DatePicker name="startsAt" label="Inicio" withTime />);

      await userEvent.click(screen.getByRole("textbox", { name: "Inicio" }));

      const calendar = screen.getByRole("group", { name: "Calendario" });
      await vi.waitFor(() => {
        expect(calendar.style.top).toBe(want.top);
        expect(calendar.style.left).toBe(want.left);
        expect(calendar.style.maxHeight).toBe(want["max-height"]);
      });
    },
  );

  it("stores the picked day as UTC midnight and shows it localized", async () => {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(new Date(2026, 2, 10, 12));
    const onSubmit = vi.fn();
    render(() => {
      const form = createForm({
        schema: v.object({
          startsAt: v.pipe(v.string(), v.nonEmpty("Este campo es requerido")),
        }),
        initialInput: { startsAt: "" },
      });
      return (
        <Form of={form} onSubmit={onSubmit}>
          <Field of={form} path={["startsAt"]}>
            {(field) => (
              <DatePicker
                {...field.props}
                value={field.input}
                error={field.errors?.[0]}
                submitted={form.isSubmitted}
                label="Inicio"
              />
            )}
          </Field>
          <button type="submit">Enviar</button>
        </Form>
      );
    });
    const input = screen.getByRole("textbox", { name: "Inicio" });

    await userEvent.click(input);
    await userEvent.click(
      screen.getByRole("button", { name: "15 de mar del 2026" }),
    );
    await userEvent.click(screen.getByRole("button", { name: "Enviar" }));

    expect(input).toHaveValue("15 de mar del 2026");
    expect(onSubmit).toHaveBeenCalledWith(
      { startsAt: "2026-03-15T00:00:00Z" },
      expect.anything(),
    );
  });

  it("shows the required error after submitting empty", async () => {
    render(() => {
      const form = createForm({
        schema: v.object({
          startsAt: v.pipe(v.string(), v.nonEmpty("Este campo es requerido")),
        }),
        initialInput: { startsAt: "" },
      });
      return (
        <Form of={form} onSubmit={vi.fn()}>
          <Field of={form} path={["startsAt"]}>
            {(field) => (
              <DatePicker
                {...field.props}
                value={field.input}
                error={field.errors?.[0]}
                submitted={form.isSubmitted}
                label="Inicio"
              />
            )}
          </Field>
          <button type="submit">Enviar</button>
        </Form>
      );
    });

    await userEvent.click(screen.getByRole("button", { name: "Enviar" }));

    expect(
      screen.getByRole("textbox", { name: "Inicio" }),
    ).toHaveAccessibleErrorMessage("Este campo es requerido");
  });

  function renderPicker(props: {
    value?: string;
    withTime?: boolean;
    minDate?: string;
    maxDate?: string;
  }) {
    vi.useFakeTimers({ toFake: ["Date"] });
    vi.setSystemTime(new Date(2026, 2, 10, 12));
    // The picker writes the stored value, then the shown text, into the same input.
    const stored: string[] = [];
    render(() => (
      <DatePicker
        name="date"
        label="Fecha"
        onInput={(event) => stored.push(event.currentTarget.value)}
        {...props}
      />
    ));
    const values = () => stored;
    return { input: screen.getByRole("textbox", { name: "Fecha" }), values };
  }

  it.each([
    { name: "before the minimum", day: "4 de mar del 2026", want: true },
    { name: "the minimum", day: "5 de mar del 2026", want: false },
    { name: "the maximum", day: "20 de mar del 2026", want: false },
    { name: "after the maximum", day: "21 de mar del 2026", want: true },
  ])("disables days $name", async ({ day, want }) => {
    const { input } = renderPicker({
      minDate: "2026-03-05",
      maxDate: "2026-03-20",
    });
    await userEvent.click(input);

    const button = screen.getByRole("button", { name: day });
    expect(button.hasAttribute("disabled")).toBe(want);
  });

  it("drills up to months and years and back to a day", async () => {
    const { input, values } = renderPicker({});
    await userEvent.click(input);

    await userEvent.click(screen.getByRole("button", { name: "mar de 2026" }));
    await userEvent.click(screen.getByRole("button", { name: "2026" }));
    expect(screen.getByText("2016 - 2027")).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: "2027" }));
    await userEvent.click(
      screen.getByRole("button", { name: "julio de 2027" }),
    );
    await userEvent.click(
      screen.getByRole("button", { name: "8 de jul del 2027" }),
    );

    expect(values()).toEqual(["2027-07-08T00:00:00Z"]);
  });

  it("keeps the time of day when picking a day with time", async () => {
    const { input, values } = renderPicker({
      withTime: true,
      value: toBackendDateTime(new Date(2026, 2, 15, 14, 30)),
    });
    await userEvent.click(input);

    await userEvent.click(
      screen.getByRole("button", { name: "12 de mar del 2026" }),
    );

    expect(values()).toEqual([
      toBackendDateTime(new Date(2026, 2, 12, 14, 30)),
    ]);
  });

  it("clamps a typed hour to 23", async () => {
    const { input, values } = renderPicker({
      withTime: true,
      value: toBackendDateTime(new Date(2026, 2, 15, 14, 30)),
    });
    await userEvent.click(input);

    const hour = screen.getByLabelText("Hora");
    await userEvent.clear(hour);
    await userEvent.type(hour, "30");

    expect(hour).toHaveValue(23);
    expect(values().at(-1)).toBe(
      toBackendDateTime(new Date(2026, 2, 15, 23, 30)),
    );
  });

  it("clears the date", async () => {
    const { input, values } = renderPicker({ value: "2026-03-15" });
    expect(input).toHaveValue("15 de mar del 2026");
    await userEvent.click(input);

    await userEvent.click(screen.getByRole("button", { name: "Limpiar" }));

    expect(values()).toEqual([""]);
  });

  it("stays closed when the focus arrives by keyboard", async () => {
    const { input } = renderPicker({});

    await userEvent.tab();

    expect(input).toHaveFocus();
    expect(
      screen.queryByRole("group", { name: "Calendario" }),
    ).not.toBeInTheDocument();
  });

  it.each([
    { name: "Enter", key: "{Enter}" },
    { name: "ArrowDown", key: "{ArrowDown}" },
  ])("opens with $name without submitting the form", async ({ key }) => {
    const onSubmit = vi.fn((event: SubmitEvent) => event.preventDefault());
    render(() => (
      <form onSubmit={onSubmit}>
        <DatePicker name="date" label="Fecha" />
        <button type="submit">Enviar</button>
      </form>
    ));
    await userEvent.tab();

    await userEvent.keyboard(key);

    expect(screen.getByRole("group", { name: "Calendario" })).toBeVisible();
    expect(onSubmit).not.toHaveBeenCalled();
  });

  it("closes with Escape from the calendar, keeps focus on the input and reopens with ArrowDown", async () => {
    const { input } = renderPicker({});
    await userEvent.click(input);
    const calendar = screen.getByRole("group", { name: "Calendario" });
    expect(calendar).toBeVisible();

    await userEvent.tab();
    expect(calendar).toContainElement(document.activeElement as HTMLElement);
    await userEvent.keyboard("{Escape}");

    expect(input).toHaveFocus();
    expect(calendar).not.toBeVisible();

    await userEvent.keyboard("{ArrowDown}");
    expect(calendar).toBeVisible();
  });

  it.each([
    { name: "picking a day", button: "15 de mar del 2026" },
    { name: "saving", button: "Guardar" },
    { name: "clearing", button: "Limpiar" },
  ])("returns focus to the input after $name", async ({ button }) => {
    const { input } = renderPicker({});
    await userEvent.click(input);
    const calendar = screen.getByRole("group", { name: "Calendario" });

    await userEvent.click(screen.getByRole("button", { name: button }));

    expect(input).toHaveFocus();
    expect(calendar).not.toBeVisible();
  });

  it("stays open when its text is clicked inside a focusable page", async () => {
    render(() => (
      <main tabindex="-1">
        <DatePicker name="date" label="Fecha" />
      </main>
    ));
    await userEvent.click(screen.getByLabelText("Fecha"));
    const calendar = screen.getByRole("group", { name: "Calendario" });

    await userEvent.click(screen.getByText("lu"));

    expect(calendar).toBeVisible();
  });
});
