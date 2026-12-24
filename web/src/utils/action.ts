import { errorText, isApiError } from "./api";

type Notifier = {
  info: (message: string) => void;
  error: (message: string) => void;
};

/** The error types answered with 409: what the screen shows is out of date. */
const CONFLICT_TYPES = [
  "CONFLICT",
  "CART_CHANGED",
  "SELECTION_CHANGED",
  "SELECTION_UNAVAILABLE",
];

/** Notifies the outcome instead of throwing; resolves to undefined when the action failed or was
 * aborted. Any 409 runs `onConflict`; `conflictMessage` replaces only the generic CONFLICT text. */
export async function runAction<T>(params: {
  action: () => Promise<T>;
  notify: Notifier;
  onSuccess?: (result: T) => void;
  successMessage?: string;
  conflictMessage?: string;
  onConflict?: () => void;
}): Promise<T | undefined> {
  let result: T;
  try {
    result = await params.action();
  } catch (err) {
    if (err instanceof DOMException && err.name === "AbortError") {
      return undefined;
    }

    const conflict = CONFLICT_TYPES.some((type) => isApiError(err, type));
    params.notify.error(
      isApiError(err, "CONFLICT") && params.conflictMessage
        ? params.conflictMessage
        : errorText(err),
    );
    if (conflict) params.onConflict?.();
    return undefined;
  }

  params.onSuccess?.(result);
  if (params.successMessage) params.notify.info(params.successMessage);
  return result;
}
