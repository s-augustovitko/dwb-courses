import { createForm, Field, getInput, reset } from "@formisch/solid/v2";
import {
  type Component,
  createDeferred,
  createEffect,
  createMemo,
  isPending,
  Show,
} from "solid-js";
import * as v from "valibot";
import { fetchAllForms, toFormOption } from "~/components/forms";
import {
  Input,
  MultiSelect,
  Pagination,
  Select,
  type SelectOption,
} from "~/components/global";
import { AdminWrapper } from "~/components/layout";
import {
  RegistrationTable,
  STATUS_OPTIONS,
} from "~/components/registration-admin";
import type { RegistrationList } from "~/models";
import { useSession } from "~/stores";
import {
  apiUrl,
  Method,
  request,
  searchText,
  toggleValue,
  useSearch,
} from "~/utils";

const PAGE_SIZE = 50;
/** The server caps `offset` at 1,000,000. */
const MAX_PAGE = Math.floor(1_000_000 / PAGE_SIZE);
const SEARCH_DEBOUNCE_MS = 300;
const ALL_FORMS: SelectOption = { value: "", label: "Todos los formularios" };

/** The backend's `q` rules: max=100,trimmed,singleline,maxwords=10. */
const searchSchema = v.object({ q: searchText(100, 10) });

type Filters = {
  formId: string | null;
  status: string[];
  q: string | null;
  page: string | null;
};

/** Zero-based; hand-edited values are clamped to what the server accepts. */
const toPage = (raw: string | null) =>
  Math.min(Math.max(Math.trunc(Number(raw ?? "0")) || 0, 0), MAX_PAGE);

const filterQuery = (filters: Filters) => ({
  ...(filters.formId ? { formId: filters.formId } : {}),
  ...(filters.status.length > 0 ? { status: filters.status } : {}),
  ...(filters.q ? { q: filters.q } : {}),
});

/** Tagged with its page: the shown list lags behind the URL while the next one loads. */
async function fetchRegistrations(filters: Filters) {
  const page = toPage(filters.page);
  const list = await request<RegistrationList>("registration", Method.GET, {
    query: {
      ...filterQuery(filters),
      limit: String(PAGE_SIZE),
      offset: String(page * PAGE_SIZE),
    },
  });
  return { ...list, page };
}

const AdminRegistrationsView: Component = () => {
  const { canWrite } = useSession();
  const [search, setSearch] = useSearch();
  const filters = (): Filters => ({
    formId: search().get("formId"),
    status: search().getAll("status"),
    q: search().get("q"),
    page: search().get("page"),
  });

  const forms = createMemo(fetchAllForms);
  // The first list waits with the page; later filter, search or page changes keep the shown rows
  // until the new ones arrive, so the page keeps its height and scroll position.
  const registrations = createDeferred(() => fetchRegistrations(filters()));

  // Validated on every keystroke: the search runs while typing, not on submit.
  const searchForm = createForm({
    schema: searchSchema,
    initialInput: { q: "" },
    validate: "input",
  });
  const typedSearch = () => getInput(searchForm, { path: ["q"] }) ?? "";

  // The search the box and the URL last agreed on. A different one in the URL came from outside
  // (a link, back/forward) and replaces what is typed.
  let agreedSearch: string | undefined;
  createEffect(
    () => filters().q ?? "",
    (q) => {
      if (q === agreedSearch) return;
      agreedSearch = q;
      reset(searchForm, { initialInput: { q } });
    },
  );

  // Searches valid text after a pause; a new keystroke cancels the wait.
  createEffect(
    () => typedSearch(),
    (typed) => {
      const parsed = v.safeParse(searchSchema, { q: typed });
      if (!parsed.success || parsed.output.q === agreedSearch) return;
      const timer = setTimeout(() => {
        agreedSearch = parsed.output.q;
        setSearch(
          { q: parsed.output.q || undefined, page: undefined },
          { replace: true },
        );
      }, SEARCH_DEBOUNCE_MS);
      return () => clearTimeout(timer);
    },
  );

  // New rows change the page's height; a focused page button must stay on screen.
  createEffect(
    () => registrations(),
    () => {
      const focused = document.activeElement;
      if (focused?.closest(".pagination")) {
        focused.scrollIntoView({ block: "nearest" });
      }
    },
  );

  // Memos, so filter and search changes that keep the numbers don't rebuild the pagination.
  const page = createMemo(() => toPage(filters().page));
  // The list has no total, only hasMore: offer pages up to the next one. While a page loads,
  // the shown list is the previous page's, so the pages it proved to exist stay offered.
  const totalPages = createMemo(() => {
    const shown = registrations();
    return Math.max(page(), shown.page) + 1 + (shown.hasMore ? 1 : 0);
  });
  const hasFilters = () =>
    Boolean(filters().formId || filters().status.length > 0 || filters().q);
  const formOptions = () => [ALL_FORMS, ...forms().map(toFormOption)];
  const exportHref = () =>
    apiUrl("registration/export", filterQuery(filters()));

  function handleFormChange(formId: string) {
    setSearch({ formId: formId || undefined, page: undefined });
  }

  function handleStatusToggle(
    event: Event & { currentTarget: HTMLInputElement },
  ) {
    const next = toggleValue(filters().status, event.currentTarget);
    setSearch({ status: next, page: undefined });
  }

  function handleClearFilters() {
    agreedSearch = "";
    reset(searchForm, { initialInput: { q: "" } });
    setSearch({
      formId: undefined,
      status: undefined,
      q: undefined,
      page: undefined,
    });
  }

  function handlePageChange(next: number) {
    setSearch({ page: next > 1 ? String(next - 1) : undefined });
  }

  return (
    <AdminWrapper
      title="Inscripciones"
      right={
        <div class="buttons">
          {/* download: the router leaves the link to the browser. */}
          <a class="button" href={exportHref()} download>
            Exportar CSV
          </a>

          <Show when={canWrite()}>
            <a class="button is-primary" href="/admin/registrations/new">
              Nueva inscripción
            </a>
          </Show>
        </div>
      }
    >
      <div class="columns">
        <div class="column">
          <Select
            name="formFilter"
            label="Formulario"
            options={formOptions()}
            value={filters().formId ?? ""}
            onChange={(e) => handleFormChange(e.currentTarget.value)}
          />
        </div>
        <div class="column">
          <MultiSelect
            name="statusFilter"
            label="Estado"
            hint="Sin elegir: todos, menos borradores"
            options={STATUS_OPTIONS}
            value={filters().status}
            onChange={handleStatusToggle}
          />
        </div>
        <div class="column">
          <Field of={searchForm} path={["q"]}>
            {(field) => (
              <Input
                {...field.props}
                value={field.input}
                error={field.errors?.[0]}
                edited={field.isEdited}
                submitted={searchForm.isSubmitted}
                label="Buscar"
                hint="Nombre, documento o correo"
                type="text"
              />
            )}
          </Field>
        </div>
      </div>

      <Show when={hasFilters()}>
        <button
          type="button"
          class="button is-small is-text mb-3"
          onClick={handleClearFilters}
        >
          Limpiar filtros
        </button>
      </Show>

      <RegistrationTable
        items={registrations().items}
        busy={isPending(() => registrations())}
      />

      <Pagination
        page={page() + 1}
        totalPages={totalPages()}
        onPageChange={handlePageChange}
      />
    </AdminWrapper>
  );
};

export default AdminRegistrationsView;
