import { createRouter } from "@solidjs/router";
import { type Component, lazy } from "solid-js";
import { ErrorLoadingWrapper, Toast } from "~/components/layout";
import NotFound from "~/routes/404View";
import PublicLayout from "~/routes/PublicLayout";
import {
  PublicAboutView,
  PublicFormsView,
  PublicFormView,
  PublicHomeView,
} from "~/routes/public";
import { NotificationProvider } from "~/stores";

const idFilter = {
  id: /^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/,
};

// Lazy so visitors download the admin app, payment scripts and QR encoder only when needed.
const Router = createRouter({
  routes: [
    {
      path: "/",
      component: PublicLayout,
      children: [
        { path: "/", component: PublicHomeView },
        { path: "/about", component: PublicAboutView },
        {
          path: "/forms",
          children: [
            { path: "/", component: PublicFormsView },
            {
              path: "/:id",
              component: PublicFormView,
              matchFilters: idFilter,
            },
          ],
        },
        {
          path: "/registrations/:token",
          component: lazy(() => import("~/routes/public/CartView")),
        },
        {
          path: "/registrations/:token/qr",
          component: lazy(() => import("~/routes/public/QrView")),
        },
        { path: "*404", component: NotFound },
      ],
    },
    {
      path: "/admin",
      component: lazy(() => import("~/routes/AdminLayout")),
      children: [
        {
          path: "/",
          component: lazy(() => import("~/routes/admin/HomeView")),
        },
        {
          path: "/forms",
          children: [
            {
              path: "/",
              component: lazy(() => import("~/routes/admin/forms/FormsView")),
            },
            {
              path: "/:id",
              component: lazy(
                () => import("~/routes/admin/forms/FormsEditView"),
              ),
              matchFilters: idFilter,
            },
          ],
        },
        {
          path: "/registrations",
          children: [
            {
              path: "/",
              component: lazy(() => import("~/routes/admin/RegistrationsView")),
            },
            {
              path: "/new",
              component: lazy(
                () => import("~/routes/admin/NewRegistrationView"),
              ),
            },
            {
              path: "/:id",
              component: lazy(() => import("~/routes/admin/RegistrationView")),
              matchFilters: idFilter,
            },
          ],
        },
        {
          path: "/currencies",
          component: lazy(() => import("~/routes/admin/CurrenciesView")),
        },
        {
          path: "/id-types",
          component: lazy(() => import("~/routes/admin/IdTypesView")),
        },
        {
          path: "/users",
          component: lazy(() => import("~/routes/admin/UsersView")),
        },
        { path: "*404", component: NotFound },
      ],
    },
  ],
});

const App: Component = () => (
  <NotificationProvider>
    <Router>
      {(props) => (
        <>
          <Toast />
          <ErrorLoadingWrapper>{props.children}</ErrorLoadingWrapper>
        </>
      )}
    </Router>
  </NotificationProvider>
);

export default App;
