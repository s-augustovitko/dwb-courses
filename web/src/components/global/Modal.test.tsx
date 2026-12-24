import { render, screen } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { createSignal } from "solid-js";
import { describe, expect, it, vi } from "vitest";
import { Modal } from "./Modal";

function renderModal(props: { open: boolean; loading?: boolean }) {
  const onClose = vi.fn();
  render(() => (
    <Modal
      open={props.open}
      loading={props.loading}
      title="Editar DNI"
      onClose={onClose}
      footer={<button type="button">Guardar</button>}
    >
      <p>Contenido</p>
    </Modal>
  ));
  return onClose;
}

describe("Modal", () => {
  it("renders nothing while closed", () => {
    renderModal({ open: false });

    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(document.documentElement).not.toHaveClass("is-clipped");
  });

  it("renders the title, body and a single footer, and clips the page", () => {
    renderModal({ open: true });

    expect(
      screen.getByRole("dialog", { name: "Editar DNI" }),
    ).toHaveTextContent("Contenido");
    expect(screen.getAllByRole("button", { name: "Guardar" })).toHaveLength(1);
    expect(document.documentElement).toHaveClass("is-clipped");
  });

  it.each([
    { name: "Escape", input: async () => userEvent.keyboard("{Escape}") },
    {
      name: "close button",
      input: async () =>
        userEvent.click(screen.getByRole("button", { name: "Cerrar" })),
    },
  ])("closes with $name", async ({ input }) => {
    const onClose = renderModal({ open: true });

    await input();

    expect(onClose).toHaveBeenCalledOnce();
  });

  it("moves focus into the dialog and back to the opener once closed", async () => {
    const [open, setOpen] = createSignal(false);
    render(() => (
      <>
        <button type="button" onClick={() => setOpen(true)}>
          Abrir
        </button>
        <Modal open={open()} title="Editar DNI" onClose={() => setOpen(false)}>
          <p>Contenido</p>
        </Modal>
      </>
    ));

    await userEvent.click(screen.getByRole("button", { name: "Abrir" }));
    expect(screen.getByRole("dialog", { name: "Editar DNI" })).toHaveFocus();

    await userEvent.keyboard("{Escape}");
    expect(screen.getByRole("button", { name: "Abrir" })).toHaveFocus();
  });

  it.each([
    {
      name: "Tab on the last control",
      from: "Guardar",
      shift: false,
      want: "Cerrar",
    },
    {
      name: "Shift+Tab on the first control",
      from: "Cerrar",
      shift: true,
      want: "Guardar",
    },
  ])("wraps focus with $name", async ({ from, shift, want }) => {
    renderModal({ open: true });
    screen.getByRole("button", { name: from }).focus();

    await userEvent.tab({ shift });

    expect(screen.getByRole("button", { name: want })).toHaveFocus();
  });

  it("moves Shift+Tab from the dialog itself to its last control", async () => {
    renderModal({ open: true });
    expect(screen.getByRole("dialog", { name: "Editar DNI" })).toHaveFocus();

    await userEvent.tab({ shift: true });

    expect(screen.getByRole("button", { name: "Guardar" })).toHaveFocus();
  });

  it("makes the rest of the page inert while open, except the toasts", async () => {
    const [open, setOpen] = createSignal(true);
    render(() => (
      <>
        <div class="toast-container">
          <button type="button">Aviso</button>
        </div>
        <button type="button">Antes</button>
        <main>
          <Modal
            open={open()}
            title="Editar DNI"
            onClose={() => setOpen(false)}
          >
            <button type="button">Guardar</button>
          </Modal>
        </main>
        <button type="button">Después</button>
      </>
    ));
    const button = (name: string) => screen.getByRole("button", { name });

    expect(button("Antes")).toHaveAttribute("inert");
    expect(button("Después")).toHaveAttribute("inert");
    expect(button("Aviso").closest("[inert]")).toBeNull();
    expect(button("Guardar").closest("[inert]")).toBeNull();

    await userEvent.keyboard("{Escape}");

    expect(document.querySelector("[inert]")).toBeNull();
  });

  it("ignores Escape and the close button while loading", async () => {
    const onClose = renderModal({ open: true, loading: true });

    await userEvent.keyboard("{Escape}");
    await userEvent.click(screen.getByRole("button", { name: "Cerrar" }));

    expect(onClose).not.toHaveBeenCalled();
    expect(screen.getByRole("button", { name: "Cerrar" })).toHaveAttribute(
      "aria-disabled",
      "true",
    );
  });
});
