import { useLocation, useNavigate } from "@solidjs/router";
import { type Component, createEffect, createMemo, For, Show } from "solid-js";
import { fetchPublicForms } from "~/components/registration";
import { usePageTitle } from "~/utils";

const PublicFormsView: Component = () => {
  const navigate = useNavigate();
  const location = useLocation<{ stay?: boolean }>();

  usePageTitle(() => "Inscripciones");
  const forms = createMemo(() => fetchPublicForms());

  // A single form opens right away, unless the person came back from it.
  createEffect(
    () => ({ list: forms(), stay: Boolean(location.state?.stay) }),
    ({ list, stay }) => {
      if (list.length === 1 && !stay) {
        navigate(`/forms/${list[0].id}`, { replace: true });
      }
    },
  );

  return (
    <div>
      <h1 class="title">Inscripciones</h1>

      <Show
        when={forms().length > 0}
        fallback={<p>No hay formularios disponibles por ahora.</p>}
      >
        <For each={forms()}>
          {(form) => (
            <a class="box is-block" href={`/forms/${form.id}`}>
              {form.title}
            </a>
          )}
        </For>
      </Show>
    </div>
  );
};

export default PublicFormsView;
