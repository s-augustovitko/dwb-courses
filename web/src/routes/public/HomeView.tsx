import type { Component } from "solid-js";
import { usePageTitle } from "~/utils";

const PublicHomeView: Component = () => {
  usePageTitle(() => "Inicio");

  return (
    <>
      <h1 class="title">Inicio</h1>
      <p class="subtitle">Estamos preparando esta página</p>
    </>
  );
};

export default PublicHomeView;
