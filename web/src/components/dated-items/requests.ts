import { Method, request } from "~/utils";
import type { DatedItem, DatedItemConfig } from "./config";

type ItemResponse = Omit<DatedItem, "date"> &
  Partial<Record<DatedItemConfig["dateKey"], string>>;

/** A form's sessions or meals, active or not, with their date under one name. */
export async function fetchDatedItems(
  config: DatedItemConfig,
  formId: string,
  active: boolean,
): Promise<DatedItem[]> {
  const list = await request<ItemResponse[]>(
    `form/${formId}/${config.path}`,
    Method.GET,
    { query: { active: String(active) } },
  );
  return list.map((raw) => ({ ...raw, date: raw[config.dateKey] ?? "" }));
}
