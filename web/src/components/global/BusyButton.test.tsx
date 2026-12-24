import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { BusyButton } from "./BusyButton";

describe("BusyButton", () => {
  it.each([
    { name: "idle", busy: false, wantCalls: 1, wantDisabled: null },
    { name: "busy", busy: true, wantCalls: 0, wantDisabled: "true" },
  ])(
    "keeps its focus and runs its click only when $name",
    async ({ busy, wantCalls, wantDisabled }) => {
      const onClick = vi.fn();
      render(() => (
        <BusyButton type="button" class="button" busy={busy} onClick={onClick}>
          Guardar
        </BusyButton>
      ));
      const button = screen.getByRole("button", { name: "Guardar" });

      await userEvent.click(button);
      await userEvent.keyboard("{Enter}");

      expect(onClick).toHaveBeenCalledTimes(wantCalls * 2);
      expect(button).toHaveFocus();
      expect(button).toBeEnabled();
      expect(button.getAttribute("aria-disabled")).toBe(wantDisabled);
    },
  );

  it.each([
    { name: "idle", busy: false, wantSubmits: 1 },
    { name: "busy", busy: true, wantSubmits: 0 },
  ])("submits its form only when $name", async ({ busy, wantSubmits }) => {
    const onSubmit = vi.fn((event: SubmitEvent) => event.preventDefault());
    render(() => (
      <form onSubmit={onSubmit}>
        <BusyButton type="submit" class="button" busy={busy}>
          Enviar
        </BusyButton>
      </form>
    ));

    await userEvent.click(screen.getByRole("button", { name: "Enviar" }));

    expect(onSubmit).toHaveBeenCalledTimes(wantSubmits);
  });

  it("stays disabled for other reasons", () => {
    render(() => (
      <BusyButton type="button" class="button" busy={false} disabled>
        Pagar
      </BusyButton>
    ));

    expect(screen.getByRole("button", { name: "Pagar" })).toBeDisabled();
  });
});
