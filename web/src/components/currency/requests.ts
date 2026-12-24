import type { Currency } from "~/models";
import { Method, request } from "~/utils";

export const fetchCurrencies = (active: "true" | "false") =>
  request<Currency[]>("currency", Method.GET, { query: { active } });
