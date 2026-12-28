import { describe, expect, it, vi } from "vitest";
import { runAction } from "./action";
import { ApiError } from "./api";

function notifier() {
  return { info: vi.fn(), error: vi.fn() };
}

describe("runAction", () => {
  it("resolves to the result and notifies success", async () => {
    const notify = notifier();
    const onSuccess = vi.fn();

    await expect(
      runAction({
        action: () => Promise.resolve(7),
        notify,
        onSuccess,
        successMessage: "Listo",
      }),
    ).resolves.toBe(7);
    expect(onSuccess).toHaveBeenCalledWith(7);
    expect(notify.info).toHaveBeenCalledWith("Listo");
    expect(notify.error).not.toHaveBeenCalled();
  });

  it.each([
    {
      name: "API error",
      input: { err: new ApiError("PERMISSION"), conflictMessage: undefined },
      want: {
        message: "No tienes permisos para realizar esa acción",
        conflict: false,
      },
    },
    {
      name: "conflict with its own text",
      input: { err: new ApiError("CONFLICT"), conflictMessage: "Ya cambió" },
      want: { message: "Ya cambió", conflict: true },
    },
    {
      name: "conflict without its own text",
      input: { err: new ApiError("CONFLICT"), conflictMessage: undefined },
      want: {
        message:
          "No se puede realizar la acción en el estado actual. Actualiza la página e inténtalo de nuevo.",
        conflict: true,
      },
    },
    {
      name: "changed cart, keeping its own text",
      input: {
        err: new ApiError("CART_CHANGED"),
        conflictMessage: "Ya cambió",
      },
      want: {
        message:
          "Los precios de tu inscripción cambiaron. Revisa el nuevo total y vuelve a intentarlo.",
        conflict: true,
      },
    },
    {
      name: "changed selection",
      input: {
        err: new ApiError("SELECTION_CHANGED"),
        conflictMessage: undefined,
      },
      want: {
        message:
          "Tu selección cambió porque el formulario se actualizó. Revisa tus sesiones, comidas y el nuevo total, y vuelve a intentarlo.",
        conflict: true,
      },
    },
    {
      name: "unavailable selection",
      input: {
        err: new ApiError("SELECTION_UNAVAILABLE"),
        conflictMessage: undefined,
      },
      want: {
        message:
          "Tu selección ya no está disponible (moneda o sesiones). Elige otra y vuelve a intentarlo.",
        conflict: true,
      },
    },
  ])(
    "notifies a failure instead of throwing: $name",
    async ({ input, want }) => {
      const notify = notifier();
      const onConflict = vi.fn();
      const onSuccess = vi.fn();

      await expect(
        runAction({
          action: () => Promise.reject(input.err),
          notify,
          onSuccess,
          onConflict,
          conflictMessage: input.conflictMessage,
          successMessage: "Listo",
        }),
      ).resolves.toBeUndefined();
      expect(notify.error).toHaveBeenCalledWith(want.message);
      expect(onConflict).toHaveBeenCalledTimes(want.conflict ? 1 : 0);
      expect(onSuccess).not.toHaveBeenCalled();
      expect(notify.info).not.toHaveBeenCalled();
    },
  );

  it("stays quiet when the request was aborted", async () => {
    const notify = notifier();

    await expect(
      runAction({
        action: () => Promise.reject(new DOMException("stop", "AbortError")),
        notify,
      }),
    ).resolves.toBeUndefined();
    expect(notify.error).not.toHaveBeenCalled();
  });
});
