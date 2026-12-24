import { createRoot, flush } from "solid-js";
import { describe, expect, it } from "vitest";
import {
  createLocalTable,
  emptyListText,
  sortIndicator,
  toggleValue,
} from "./filtersort";

type Row = { name: string; age: number };

const ROWS: Row[] = [
  { name: "Carla", age: 30 },
  { name: "ana", age: 25 },
  { name: "Beto", age: 41 },
];

// The table is created under a root; writes happen outside it, like event handlers do.
function withTable(
  rows: Row[],
  run: (table: ReturnType<typeof createLocalTable<Row>>) => void,
) {
  let dispose = () => {};
  const table = createRoot((disposeRoot) => {
    dispose = disposeRoot;
    return createLocalTable(() => rows, ["name"]);
  });
  try {
    run(table);
  } finally {
    dispose();
  }
}

const names = (rows: Row[]) => rows.map((row) => row.name);

describe("createLocalTable", () => {
  it("searches the configured fields, ignoring case and spaces", () => {
    withTable(ROWS, (table) => {
      table.setSearch("  AN ");
      flush();
      expect(names(table.paged())).toEqual(["ana"]);
    });
  });

  it("cycles a column through ascending, descending and unsorted", () => {
    withTable(ROWS, (table) => {
      table.sortBy("age");
      flush();
      expect(names(table.paged())).toEqual(["ana", "Carla", "Beto"]);
      expect(table.sortDir()).toBe("asc");

      table.sortBy("age");
      flush();
      expect(names(table.paged())).toEqual(["Beto", "Carla", "ana"]);

      table.sortBy("age");
      flush();
      expect(table.sortKey()).toBe("");
      expect(names(table.paged())).toEqual(["Carla", "ana", "Beto"]);
    });
  });

  it("keeps the same rows when a search change matches the same items", () => {
    withTable(ROWS, (table) => {
      const before = table.paged();

      table.setSearch(" ");
      flush();

      expect(table.paged()).toBe(before);
    });
  });

  it("pages 25 rows at a time and clamps the page", () => {
    const many = Array.from({ length: 30 }, (_, i) => ({
      name: `n${i}`,
      age: i,
    }));
    withTable(many, (table) => {
      expect(table.totalPages()).toBe(2);
      table.setPage(5);
      flush();
      expect(table.page()).toBe(2);
      expect(table.paged()).toHaveLength(5);

      table.setSearch("n1");
      flush();
      expect(table.page()).toBe(1);
    });
  });
});

describe("sortIndicator", () => {
  it.each([
    {
      name: "other column",
      input: { sortKey: "age", dir: "asc" as const },
      want: "",
    },
    {
      name: "ascending",
      input: { sortKey: "name", dir: "asc" as const },
      want: "▲",
    },
    {
      name: "descending",
      input: { sortKey: "name", dir: "desc" as const },
      want: "▼",
    },
  ])("$name", ({ input, want }) => {
    expect(sortIndicator(input.sortKey, "name", input.dir)).toBe(want);
  });
});

describe("toggleValue", () => {
  it.each([
    {
      name: "adds a checked value",
      input: { values: ["a"], value: "b", checked: true },
      want: ["a", "b"],
    },
    {
      name: "removes an unchecked value",
      input: { values: ["a", "b"], value: "a", checked: false },
      want: ["b"],
    },
    {
      name: "never duplicates",
      input: { values: ["a"], value: "a", checked: true },
      want: ["a"],
    },
  ])("$name", ({ input, want }) => {
    expect(toggleValue(input.values, input)).toEqual(want);
  });
});

describe("emptyListText", () => {
  it.each([
    { name: "no search", input: "", want: "No hay usuarios" },
    { name: "only spaces", input: "   ", want: "No hay usuarios" },
    { name: "a search", input: "ana", want: 'No hay resultados para "ana"' },
    {
      name: "a search with spaces around",
      input: "  José Ñ  ",
      want: 'No hay resultados para "José Ñ"',
    },
  ])("names what is empty: $name", ({ input, want }) => {
    expect(emptyListText(input, "No hay usuarios")).toBe(want);
  });
});
