import type { Discount, StaffRegistration } from "~/models";
import { Method, request, undefinedIfNotFound } from "~/utils";

export const registrationPath = (orderId: string, suffix = "") =>
  `registration/${encodeURIComponent(orderId)}${suffix}`;

/** Undefined when the order does not exist. */
export const fetchRegistration = (orderId: string) =>
  request<StaffRegistration>(registrationPath(orderId), Method.GET).catch(
    undefinedIfNotFound,
  );

/** The discounts staff may add by hand: the form's OTHER discounts. */
export const fetchManualDiscounts = (formId: string) =>
  request<Discount[]>(
    `form/${encodeURIComponent(formId)}/discount`,
    Method.GET,
  ).then((all) => all.filter((item) => item.discountType === "OTHER"));
