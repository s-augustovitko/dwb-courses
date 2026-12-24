import { render, screen, within } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { ActiveConfirmModal, ConfirmModal } from "./ConfirmModal";

describe("ConfirmModal", () => {
  it("shows the confirm button as loading until the confirmation settles", async () => {
    let finish = () => {};
    const onConfirm = vi.fn(
      () =>
        new Promise<void>((resolve) => {
          finish = resolve;
        }),
    );
    render(() => (
      <ConfirmModal
        open
        title="Eliminar"
        message="¿Seguro?"
        danger
        onCancel={vi.fn()}
        onConfirm={onConfirm}
      />
    ));
    const confirm = screen.getByRole("button", { name: "Confirmar" });

    await userEvent.click(confirm);
    await userEvent.click(confirm);

    expect(onConfirm).toHaveBeenCalledOnce();
    expect(confirm).toHaveClass("is-loading");
    expect(confirm).toHaveFocus();
    expect(screen.getByRole("button", { name: "Cancelar" })).toHaveAttribute(
      "aria-disabled",
      "true",
    );

    finish();
    await vi.waitFor(() => expect(confirm).not.toHaveClass("is-loading"));
  });

  it.each([
    {
      name: "disable with a warning",
      input: { active: false, disableWarning: "Ya no se mostrará." },
      want: {
        title: "Deshabilitar moneda",
        message: "¿Seguro que deseas deshabilitar Soles? Ya no se mostrará.",
        color: "is-danger",
      },
    },
    {
      name: "enable ignores the warning",
      input: { active: true, disableWarning: "Ya no se mostrará." },
      want: {
        title: "Habilitar moneda",
        message: "¿Seguro que deseas habilitar Soles?",
        color: "is-primary",
      },
    },
  ])("words the active toggle: $name", ({ input, want }) => {
    render(() => (
      <ActiveConfirmModal
        noun="moneda"
        pending={{ active: input.active }}
        name="Soles"
        disableWarning={input.disableWarning}
        onCancel={vi.fn()}
        onConfirm={() => Promise.resolve()}
      />
    ));

    const dialog = screen.getByRole("dialog", { name: want.title });
    expect(dialog).toHaveTextContent(want.message);
    // Only a destructive action is red.
    expect(
      within(dialog).getByRole("button", { name: want.title.split(" ")[0] }),
    ).toHaveClass(want.color);
  });
});
