import type { Component, StoreSetter } from "solid-js";
import type { CurrencyRef } from "~/models";
import { type DatedItem, mealConfig, sessionConfig } from "./config";
import { DatedItemsSection } from "./DatedItemsSection";

export { type DatedItem, mealConfig, sessionConfig } from "./config";
export * from "./requests";

type Props = {
  formId: string;
  isActive: boolean;
  currencies: CurrencyRef[];
  items: DatedItem[];
  setItems: StoreSetter<DatedItem[]>;
  onRefresh: () => void;
};

export const SessionsSection: Component<Props> = (props) => (
  <DatedItemsSection config={sessionConfig} {...props} />
);

export const MealsSection: Component<Props> = (props) => (
  <DatedItemsSection config={mealConfig} {...props} />
);
