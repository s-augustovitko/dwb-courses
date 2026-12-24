import type { ParentComponent } from "solid-js";
import type { TooltipPosition } from "./chartist";

export const ChartTooltip: ParentComponent<{ position: TooltipPosition }> = (
  props,
) => (
  <div
    class="box p-3 is-size-7 no-wrap chart-tooltip"
    role="tooltip"
    style={{
      [props.position.alignRight ? "right" : "left"]: `${props.position.x}px`,
      top: `${props.position.y}px`,
    }}
  >
    {props.children}
  </div>
);
