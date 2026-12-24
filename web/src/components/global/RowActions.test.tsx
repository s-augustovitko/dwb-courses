import { render, screen } from "@solidjs/testing-library";
import { describe, expect, it } from "vitest";
import { EditButton, RemoveButton } from "./RowActions";

describe("row action buttons", () => {
  it.each([
    {
      name: "edit without a title",
      input: () => <EditButton name="Ana" onClick={() => {}} />,
      want: { button: "Editar Ana", title: "Editar" },
    },
    {
      name: "edit with a title",
      input: () => (
        <EditButton name="rol de Ana" title="Editar rol" onClick={() => {}} />
      ),
      want: { button: "Editar rol de Ana", title: "Editar rol" },
    },
    {
      name: "remove without a title",
      input: () => (
        <RemoveButton verb="Eliminar" name="Ana" onClick={() => {}} />
      ),
      want: { button: "Eliminar Ana", title: "Eliminar" },
    },
    {
      name: "remove with a title",
      input: () => (
        <RemoveButton
          verb="Quitar"
          name="Soles"
          title="Quitar moneda"
          onClick={() => {}}
        />
      ),
      want: { button: "Quitar Soles", title: "Quitar moneda" },
    },
  ])("$name", ({ input, want }) => {
    render(input);

    expect(
      screen.getByRole("button", { name: want.button }),
    ).toBeInTheDocument();
    expect(screen.getByRole("img", { name: want.title })).toBeInTheDocument();
  });
});
