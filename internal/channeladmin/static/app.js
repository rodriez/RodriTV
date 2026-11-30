"use strict";

(function () {
  const alerts = () => document.getElementById("alerts");

  // A new request makes the previous error obsolete.
  document.addEventListener("htmx:beforeRequest", () => alerts().replaceChildren());

  // The server could not be reached, so there is no response to show.
  const unreachable = () => {
    const alert = document.createElement("p");
    alert.className = "alert";
    alert.textContent = "No se pudo conectar con RodriTV Web. Revisa la red y vuelve a intentar.";
    alerts().replaceChildren(alert);
  };
  document.addEventListener("htmx:sendError", unreachable);
  document.addEventListener("htmx:timeout", unreachable);

  // A logo that does not load is hidden. Image errors do not bubble.
  document.addEventListener("error", (event) => {
    if (event.target instanceof HTMLImageElement) event.target.remove();
  }, true);
})();
