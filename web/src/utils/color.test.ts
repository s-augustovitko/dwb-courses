import { describe, expect, it } from "vitest";
import { type Color, colorClass } from "./color";

describe("colorClass", () => {
  it.each([
    { name: "a color", input: { color: "info" as Color }, want: "is-info" },
    { name: "no color", input: {}, want: "" },
    { name: "empty color", input: { color: "" as Color }, want: "" },
    { name: "unknown color", input: { color: "pink" as Color }, want: "" },
    {
      name: "an error wins",
      input: { color: "info" as Color, error: "Mal" },
      want: "is-danger",
    },
  ])("$name", ({ input, want }) => {
    expect(colorClass(input)).toBe(want);
  });
});
