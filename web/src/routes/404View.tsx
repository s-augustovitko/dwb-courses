import type { Component } from "solid-js";
import { usePageTitle } from "~/utils";

const NotFound: Component = () => {
  usePageTitle(() => "No encontrado");

  return (
    <>
      <h1 class="title">404: No encontrado</h1>
      <p class="subtitle">No se encuentra la página que buscas</p>
    </>
  );
};

export default NotFound;
