import type { JSX } from "@solidjs/web";
import { children, type ParentComponent, Show } from "solid-js";
import { usePageTitle } from "~/utils";
import { BackButton } from "./BackButton";

type Props = {
  title: string;
  previous?: string;
  left?: JSX.Element;
  right?: JSX.Element;
};

export const AdminWrapper: ParentComponent<Props> = (props) => {
  usePageTitle(() => props.title);
  const resolvedLeft = children(() => props.left);
  const resolvedRight = children(() => props.right);
  const hasLeft = () => resolvedLeft.toArray().length > 0;
  const hasRight = () => resolvedRight.toArray().length > 0;

  return (
    <div class="container is-widescreen">
      <div class="is-flex is-align-items-center">
        <Show when={props.previous}>
          <BackButton href={props.previous || ""} iconOnly />
        </Show>

        <h1 class="title">{props.title}</h1>
      </div>

      {/* Columns, not a level: Bulma's mobile level centers its items; columns stack them left. */}
      <Show when={hasLeft() || hasRight()}>
        <div class="columns is-vcentered">
          <Show when={hasLeft()}>
            <div class="column is-narrow">{resolvedLeft()}</div>
          </Show>
          <Show when={hasRight()}>
            <div class="column is-flex-tablet is-justify-content-flex-end">
              {resolvedRight()}
            </div>
          </Show>
        </div>
      </Show>

      {props.children}
    </div>
  );
};
