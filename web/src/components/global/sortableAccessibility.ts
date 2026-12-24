import type { DragDropManager } from "@dnd-kit/dom";
import { isSortable } from "@dnd-kit/dom/sortable";

type Rows = {
  nameOf: (id: string | number) => string;
  count: () => number;
};

export const SORT_INSTRUCTIONS =
  "Para mover la fila, pulsa la barra espaciadora. Usa las flechas arriba y abajo para cambiar su posición y vuelve a pulsar la barra espaciadora para soltarla, o Escape para cancelar.";

/** Announces each step of a drag in Spanish, naming the rows; returns the unsubscribe. Replaces
 * dnd-kit's Accessibility plugin, which marks handles aria-pressed and the deprecated aria-grabbed. */
export function announceSorting(
  manager: DragDropManager,
  rows: Rows,
  announce: (text: string) => void,
): () => void {
  const { monitor } = manager;
  const listeners = [
    monitor.addEventListener("dragstart", ({ operation: { source } }) => {
      if (source) announce(`Moviendo ${rows.nameOf(source.id)}.`);
    }),
    monitor.addEventListener(
      "dragover",
      ({ operation: { source, target } }) => {
        if (!source || !target || source.id === target.id) return;
        announce(`${rows.nameOf(source.id)} sobre ${rows.nameOf(target.id)}.`);
      },
    ),
    monitor.addEventListener(
      "dragend",
      ({ operation: { source }, canceled }) => {
        if (!source) return;
        const name = rows.nameOf(source.id);
        announce(
          canceled || !isSortable(source)
            ? `Movimiento cancelado. ${name} vuelve a su posición.`
            : `${name} soltado en la posición ${source.index + 1} de ${rows.count()}.`,
        );
      },
    ),
  ];
  return () => {
    for (const removeListener of listeners) removeListener();
  };
}
