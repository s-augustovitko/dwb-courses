import type { JSX } from "@solidjs/web";
import { bar, type Layer, node, type SceneNode } from "chartist";
import { seriesClass, seriesColors } from "./chartist";
import type { ChartData, ChartGroup } from "./pivot";

const SINGLE_BAR_WIDTH_PX = 28;
const GROUPED_BAR_WIDTH_PX = 20;
const GROUP_GAP_PX = 4;
const LABEL_CHAR_PX = 7;
const MIN_LABEL_CHARS = 6;
const TOTAL_LABEL_OFFSET_PX = 4;
const TOTAL_LABEL_LINE_HEIGHT_PX = 14;
const TOTAL_LABEL_TOP_SPACE_PX = 20;

/** Cuts a label to its column's width; the hover shows it whole. */
export const fitLabel = (label: string, columnWidth: number) => {
  const maxChars = Math.max(
    MIN_LABEL_CHARS,
    Math.floor(columnWidth / LABEL_CHAR_PX),
  );
  return label.length > maxChars
    ? `${label.slice(0, maxChars - 1).trimEnd()}…`
    : label;
};

const barWidth = (data: ChartData) =>
  data.groups.length > 1 ? GROUPED_BAR_WIDTH_PX : SINGLE_BAR_WIDTH_PX;

export const chartStyle = (data: ChartData): JSX.CSSProperties => ({
  "--ct-bar-width": `${barWidth(data)}px`,
  ...seriesColors((data.groups[0]?.series ?? []).map((series) => series.color)),
});

/** Every group's categories in one list; values carry "group:label" as meta for the hover. */
export const chartSeries = (data: ChartData) =>
  data.groups.flatMap((group, groupIndex) =>
    group.series.map((series, seriesIndex) => ({
      name: series.name,
      className: seriesClass(seriesIndex),
      data: series.values.map((value, labelIndex) => ({
        value,
        meta: `${groupIndex}:${labelIndex}`,
      })),
    })),
  );

/** One stacked layer per group, moved apart so the groups of a label sit side by side. */
export const barLayers = (data: ChartData) => {
  const spacing = barWidth(data) + GROUP_GAP_PX;
  const middle = (data.groups.length - 1) / 2;

  return data.groups.map((group, groupIndex) => {
    const first = groupIndex * group.series.length;
    return bar({
      series: group.series.map((_, seriesIndex) => first + seriesIndex),
      stackBars: true,
      offset: (groupIndex - middle) * spacing,
    });
  });
};

export const columnTotal = (group: ChartGroup, labelIndex: number) =>
  group.series.reduce((sum, series) => sum + series.values[labelIndex], 0);

export const formatValue = (group: ChartGroup, value: number) =>
  group.formatValue?.(value) ?? String(value);

/** Room for the total block: one line per group, plus the offset. */
export const totalLabelSpace = (groupCount: number) =>
  TOTAL_LABEL_TOP_SPACE_PX +
  Math.max(0, groupCount - 1) * TOTAL_LABEL_LINE_HEIGHT_PX;

/** Draws each column's total above its stack, in the group's own format. */
export const columnTotals = (data: ChartData): Layer => ({
  type: "column-totals",
  coordinates: ["cartesian"],
  series: [],
  compose: ({ area, axes }) => {
    const { x, y } = axes;
    if (!x || !y || data.labels.length === 0) return [];

    const step = x.length / data.labels.length;
    const labels: SceneNode[] = [];

    data.labels.forEach((_, labelIndex) => {
      const totals = data.groups
        .map((group) => ({ group, total: columnTotal(group, labelIndex) }))
        .filter(({ total }) => total > 0);
      if (totals.length === 0) return;

      // One block per label (above the tallest column) keeps grouped totals
      // from overlapping each other on narrow columns.
      const tallest = Math.max(...totals.map(({ total }) => y.project(total)));
      const blockTop =
        area.y1 -
        tallest -
        TOTAL_LABEL_OFFSET_PX -
        (totals.length - 1) * TOTAL_LABEL_LINE_HEIGHT_PX;
      const center = area.x1 + step * labelIndex + step / 2;

      totals.forEach(({ group, total }, index) => {
        labels.push(
          node(
            "text",
            {
              x: center,
              y: blockTop + index * TOTAL_LABEL_LINE_HEIGHT_PX,
              "text-anchor": "middle",
            },
            "ct-column-total",
          ).text(formatValue(group, total)),
        );
      });
    });

    return labels;
  },
});
