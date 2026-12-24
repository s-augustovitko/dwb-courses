import { type Component, For } from "solid-js";
import { columnTotal, formatValue } from "./barChart";
import type { ChartData } from "./pivot";

/** The chart's values as tables, one per group, for screen readers: the drawing is an image. */
export const ChartDataTable: Component<{ title: string; data: ChartData }> = (
  props,
) => (
  <div class="is-sr-only">
    <For each={props.data.groups}>
      {(group) => (
        <table>
          <caption>
            {group.name ? `${props.title} · ${group.name}` : props.title}
          </caption>
          <thead>
            <tr>
              <th scope="col">Categoría</th>
              <For each={group.series}>
                {(series) => <th scope="col">{series.name}</th>}
              </For>
              <th scope="col">Total</th>
            </tr>
          </thead>
          <tbody>
            <For each={props.data.labels}>
              {(label, labelIndex) => (
                <tr>
                  <th scope="row">{label}</th>
                  <For each={group.series}>
                    {(series) => (
                      <td>{formatValue(group, series.values[labelIndex()])}</td>
                    )}
                  </For>
                  <td>
                    {formatValue(group, columnTotal(group, labelIndex()))}
                  </td>
                </tr>
              )}
            </For>
          </tbody>
        </table>
      )}
    </For>
  </div>
);
