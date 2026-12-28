import type { SelectOption } from "~/components/global";
import type { PublicCountry } from "~/models";

/** One option per dial code, because only the code is saved and countries share some. */
export function dialCodeOptions(countries: PublicCountry[]): SelectOption[] {
  const namesByDialCode = new Map<string, string[]>();
  for (const { name, dialCode } of countries) {
    const names = namesByDialCode.get(dialCode) ?? [];
    namesByDialCode.set(dialCode, [...names, name]);
  }

  return [...namesByDialCode].map(([dialCode, names]) => ({
    value: dialCode,
    label: `${names.join(", ")} (${dialCode})`,
  }));
}
