import { render, screen, waitFor } from "@solidjs/testing-library";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { captureArtifact } from "~/test/diagnostics";
import { SortableRows } from "./SortableRows";

type Item = { id: string; label: string };

const ITEMS: Item[] = [
  { id: "a", label: "Primero" },
  { id: "b", label: "Segundo" },
  { id: "c", label: "Tercero" },
];

function renderRows(props: { items: Item[]; canSort: boolean }) {
  const onReorder = vi.fn();
  render(() => (
    <table>
      <tbody>
        <SortableRows
          items={props.items}
          getId={(item) => item.id}
          getName={(item) => item.label}
          canSort={props.canSort}
          colSpan={1}
          emptyText="Sin elementos"
          onReorder={onReorder}
        >
          {(item) => <td>{item.label}</td>}
        </SortableRows>
      </tbody>
    </table>
  ));
  return onReorder;
}

describe("SortableRows", () => {
  it("renders a row per item with a drag handle named after it when sortable", async () => {
    renderRows({ items: ITEMS, canSort: true });

    expect(await screen.findByText("Primero")).toBeInTheDocument();
    expect(
      screen
        .getAllByRole("button", { name: /^Mover / })
        .map((b) => b.ariaLabel),
    ).toEqual(["Mover Primero", "Mover Segundo", "Mover Tercero"]);
  });

  it.each([
    { name: "sortable", input: true, want: "2" },
    { name: "read only", input: false, want: "1" },
  ])("spans the empty text over every column: $name", ({ input, want }) => {
    renderRows({ items: [], canSort: input });

    expect(screen.getByText("Sin elementos")).toHaveAttribute("colspan", want);
  });

  it("hides the drag handles when sorting is off", async () => {
    renderRows({ items: ITEMS, canSort: false });

    expect(await screen.findByText("Primero")).toBeInTheDocument();
    expect(
      screen.queryByRole("button", { name: /^Mover / }),
    ).not.toBeInTheDocument();
  });

  it("reorders with the keyboard", async () => {
    // jsdom has no layout: stack the rows 40px apart so dnd-kit can find the row below.
    vi.spyOn(Element.prototype, "getBoundingClientRect").mockImplementation(
      function (this: Element) {
        const row = this.closest("tr");
        const top = row
          ? [...(row.parentElement?.children ?? [])].indexOf(row) * 40
          : 0;
        return new DOMRect(0, top, 400, row ? 40 : 0);
      },
    );
    const onReorder = renderRows({ items: ITEMS, canSort: true });
    const handle = await screen.findByRole("button", { name: "Mover Primero" });

    expect(screen.getByRole("row", { name: /Primero/ })).toBeInTheDocument();

    handle.focus();
    await userEvent.keyboard(" ");
    await userEvent.keyboard("{ArrowDown}");
    await userEvent.keyboard(" ");

    expect(onReorder).toHaveBeenCalledWith([ITEMS[1], ITEMS[0], ITEMS[2]]);
    expect(
      await screen.findByText("Primero soltado en la posición 2 de 3."),
    ).toBeInTheDocument();
  });

  it("reads the drag handle as a plain button while dragging", async () => {
    renderRows({ items: ITEMS, canSort: true });
    const handle = await screen.findByRole("button", { name: "Mover Primero" });

    handle.focus();
    await userEvent.keyboard(" ");

    expect(await screen.findByText("Moviendo Primero.")).toBeInTheDocument();
    expect(handle).not.toHaveAttribute("aria-pressed");
    expect(handle).not.toHaveAttribute("aria-grabbed");
    await userEvent.keyboard("{Escape}");
  });

  it("explains the drag handle in Spanish", async () => {
    renderRows({ items: ITEMS, canSort: true });
    const handle = await screen.findByRole("button", { name: "Mover Primero" });

    expect(handle).toHaveAttribute("aria-roledescription", "arrastrable");
    await waitFor(() =>
      expect(handle).toHaveAccessibleDescription(
        /^Para mover la fila, pulsa la barra espaciadora/,
      ),
    );
  });

  it("mounts and toggles sorting without reactivity diagnostics", async () => {
    const { artifact } = await captureArtifact(
      async () => {
        renderRows({ items: ITEMS, canSort: true });
        await screen.findByText("Primero");
      },
      { scenario: "sortable-rows-mount" },
    );

    expect(artifact).toHaveNoDiagnostics();
  });
});
