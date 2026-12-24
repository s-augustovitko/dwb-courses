import type { Component } from "solid-js";
import { usePageTitle } from "~/utils";

const PublicAboutView: Component = () => {
  usePageTitle(() => "Sobre nosotros");

  return (
    <>
      <h1 class="title">Sobre nosotros</h1>
      <p class="subtitle">Estamos preparando esta página</p>
    </>
  );
};

export default PublicAboutView;
