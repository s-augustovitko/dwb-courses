import { useLocation } from "@solidjs/router";
import { createEffect, Errored, Loading, type ParentComponent } from "solid-js";
import { errorText } from "~/utils";
import { PageSkeleton } from "./Skeleton";

export const ErrorLoadingWrapper: ParentComponent = (props) => {
  const location = useLocation();

  return (
    <Errored
      fallback={(err, reset) => {
        // Navigating away from a failed page shows the next page again.
        createEffect(
          () => location.pathname,
          () => reset(),
          { defer: true },
        );

        return (
          <div class="container is-widescreen">
            <h1 class="title">No se pudo cargar la página</h1>
            <h2 class="subtitle">{errorText(err())}</h2>
            <button type="button" class="button" onClick={() => reset()}>
              Reintentar
            </button>
          </div>
        );
      }}
    >
      <Loading fallback={<PageSkeleton />}>{props.children}</Loading>
    </Errored>
  );
};
