import {
  autoScaleAxis,
  axisGrid,
  axisLabels,
  cartesianAxes,
  chart,
  stepAxis,
} from "chartist";
import "chartist/styles.css";
import {
  type Component,
  createEffect,
  createSignal,
  createUniqueId,
  For,
  Show,
} from "solid-js";
import {
  barLayers,
  chartSeries,
  chartStyle,
  columnTotal,
  columnTotals,
  fitLabel,
  formatValue,
  totalLabelSpace,
} from "./barChart";
import { ChartDataTable } from "./ChartDataTable";
import { ChartTooltip } from "./ChartTooltip";
import {
  CHART_HEIGHT,
  createContainerWidth,
  type TooltipPosition,
  tooltipPosition,
} from "./chartist";
import type { ChartData, ChartGroup } from "./pivot";

type Props = {
  title: string;
  data: ChartData;
};

/** A hovered column (one group) or a hovered label (every group). */
type Hover = TooltipPosition & {
  labelIndex: number;
  groupIndex?: number;
};

const ColumnDetails: Component<{ group: ChartGroup; labelIndex: number }> = (
  props,
) => (
  <>
    <p class="mb-1">
      Total:{" "}
      {formatValue(props.group, columnTotal(props.group, props.labelIndex))}
    </p>
    <For
      each={props.group.series.filter(
        (series) => series.values[props.labelIndex] > 0,
      )}
    >
      {(series) => (
        <p>
          <span class={`tag is-${series.color} mr-1`} />
          {series.name}:{" "}
          {formatValue(props.group, series.values[props.labelIndex])}
        </p>
      )}
    </For>
  </>
);

export const StackedBarChart: Component<Props> = (props) => {
  let wrapper: HTMLDivElement | undefined;
  const [container, setContainer] = createSignal<HTMLDivElement>();
  const width = createContainerWidth(container);
  const [hover, setHover] = createSignal<Hover>();

  // Recreated on every change: the data is small and it keeps the chart in sync.
  createEffect(
    () => {
      const element = container();
      const chartWidth = width();
      const data = props.data;
      return element && chartWidth > 0 && data.labels.length > 0
        ? { element, chartWidth, data }
        : undefined;
    },
    (input) => {
      if (!input) return;
      const { element, chartWidth, data } = input;

      const handle = chart(element, {
        data: { labels: data.labels, series: chartSeries(data) },
        axes: cartesianAxes([
          {
            id: "label",
            side: "bottom",
            type: stepAxis(),
            ticks: data.labels,
            labelTransform: (label) =>
              fitLabel(String(label), chartWidth / data.labels.length),
          },
          {
            id: "value",
            side: "left",
            type: autoScaleAxis(),
            low: 0,
            onlyInteger: true,
          },
        ]),
        layers: [
          axisGrid(),
          ...barLayers(data),
          columnTotals(data),
          axisLabels(),
        ],
        className: "ct-chart-bar",
        width: chartWidth,
        height: CHART_HEIGHT,
        padding: { top: totalLabelSpace(data.groups.length) },
      });

      return () => handle.destroy();
    },
  );

  /** The hovered column from a bar's meta, or the hovered label from its text. */
  function hoveredIndexes(target: Element) {
    const meta = target.closest(".ct-bar")?.getAttribute("ct:meta");
    if (meta) {
      const [groupIndex, labelIndex] = meta.split(":").map(Number);
      return { groupIndex, labelIndex };
    }

    // The X labels are drawn in label order, so equal names still resolve.
    const label = target.closest(".ct-label.ct-horizontal");
    const labelIndex = label
      ? [
          ...(container()?.querySelectorAll(".ct-label.ct-horizontal") ?? []),
        ].indexOf(label)
      : -1;
    return labelIndex >= 0 ? { labelIndex } : undefined;
  }

  function handleMouseMove(event: MouseEvent) {
    const indexes = hoveredIndexes(event.target as Element);
    if (!wrapper || !indexes) {
      setHover(undefined);
      return;
    }

    setHover({ ...indexes, ...tooltipPosition(wrapper, event) });
  }

  /** The hovered column, or every column of the label that has a value. */
  const hoveredGroups = (current: Hover) =>
    current.groupIndex === undefined
      ? props.data.groups.filter(
          (group) => columnTotal(group, current.labelIndex) !== 0,
        )
      : [props.data.groups[current.groupIndex]];

  const tooltipTitle = (current: Hover) => {
    const label = props.data.labels[current.labelIndex];
    const group =
      current.groupIndex === undefined
        ? undefined
        : props.data.groups[current.groupIndex];
    return group?.name ? `${label} · ${group.name}` : label;
  };

  const titleId = createUniqueId();

  return (
    <section class="box" aria-labelledby={titleId}>
      <h2 class="title is-5" id={titleId}>
        {props.title}
      </h2>

      <div class="tags">
        <For each={props.data.groups[0]?.series ?? []}>
          {(series) => (
            <span class={`tag is-light is-${series.color}`}>{series.name}</span>
          )}
        </For>
      </div>

      <Show
        when={props.data.labels.length > 0}
        fallback={<p class="has-text-grey">Sin datos</p>}
      >
        <div
          class="is-relative"
          role="img"
          aria-label={props.title}
          ref={wrapper}
          onMouseMove={handleMouseMove}
          onMouseLeave={() => setHover(undefined)}
        >
          <div ref={setContainer} style={chartStyle(props.data)} />

          <Show when={hover()}>
            {(current) => (
              <ChartTooltip position={current()}>
                <p class="has-text-weight-bold">{tooltipTitle(current())}</p>
                <For each={hoveredGroups(current())}>
                  {(group) => (
                    <div class="mt-2">
                      <Show
                        when={current().groupIndex === undefined && group.name}
                      >
                        <p class="has-text-weight-semibold">{group.name}</p>
                      </Show>
                      <ColumnDetails
                        group={group}
                        labelIndex={current().labelIndex}
                      />
                    </div>
                  )}
                </For>
              </ChartTooltip>
            )}
          </Show>
        </div>
        <ChartDataTable title={props.title} data={props.data} />
      </Show>
    </section>
  );
};
