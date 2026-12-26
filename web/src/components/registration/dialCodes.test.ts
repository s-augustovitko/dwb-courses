import { describe, expect, it } from "vitest";
import { dialCodeOptions } from "./dialCodes";

const PERU = { name: "Perú", dialCode: "+51", code: "PE" };
const USA = { name: "Estados Unidos", dialCode: "+1", code: "US" };
const CANADA = { name: "Canadá", dialCode: "+1", code: "CA" };

describe("dialCodeOptions", () => {
  it.each([
    { name: "no countries", countries: [], want: [] },
    {
      name: "a dial code of one country",
      countries: [PERU],
      want: [{ value: "+51", label: "Perú (+51)" }],
    },
    {
      name: "a shared dial code once, with all its countries",
      countries: [USA, CANADA, PERU],
      want: [
        { value: "+1", label: "Estados Unidos, Canadá (+1)" },
        { value: "+51", label: "Perú (+51)" },
      ],
    },
    {
      name: "a country once per dial code",
      countries: [
        { name: "Puerto Rico", dialCode: "+1787", code: "PR" },
        { name: "Puerto Rico", dialCode: "+1939", code: "PR" },
      ],
      want: [
        { value: "+1787", label: "Puerto Rico (+1787)" },
        { value: "+1939", label: "Puerto Rico (+1939)" },
      ],
    },
  ])("lists $name", ({ countries, want }) => {
    expect(dialCodeOptions(countries)).toEqual(want);
  });
});
