import type { StaffRegistration } from "~/models";
import type { Method } from "~/utils";

export type ActionProps = {
  reg: StaffRegistration;
  open: boolean;
  onClose: () => void;

  /** Sends a change to the registration (`suffix` of its path); resolves once it settled. */
  onSave: (
    suffix: string,
    method: Method,
    body?: Record<string, unknown>,
  ) => Promise<unknown>;
};

/** Memo `equals` for a modal's registration: a re-fetch while it is open keeps the input. */
export const sameRegistration = (a: StaffRegistration, b: StaffRegistration) =>
  a.orderId === b.orderId;
