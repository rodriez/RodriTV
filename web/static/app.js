"use strict";

(function () {
  const alerts = () => document.getElementById("alerts");

  // A new request makes the previous error obsolete, except when the list
  // reloads by itself: after a failed change, the error must stay.
  document.addEventListener("htmx:beforeRequest", (event) => {
    if (event.detail.elt.id !== "channels") alerts().replaceChildren();
  });

  // The server could not be reached, so there is no response to show.
  const unreachable = () => {
    const alert = document.createElement("p");
    alert.className = "alert";
    alert.textContent = "No se pudo conectar con RodriTV Web. Revisa la red y vuelve a intentar.";
    alerts().replaceChildren(alert);
  };
  document.addEventListener("htmx:sendError", unreachable);
  document.addEventListener("htmx:timeout", unreachable);

  const maxSignals = 5;

  // Each of these numbers only applies while its option is checked.
  const options = { needRefresh: "refreshRateSeconds", bufferEnabled: "bufferSize" };

  // A disabled field keeps its value, in case the option is checked again.
  const toggleOptionFields = (signal) => {
    for (const [option, number] of Object.entries(options)) {
      signal.querySelector(`[name$='.${number}']`).disabled = !signal.querySelector(`[name$='.${option}']`).checked;
    }
  };

  document.addEventListener("change", (event) => {
    const signal = event.target.closest(".signal");
    if (signal) toggleOptionFields(signal);
  });

  // Field names carry the place of their signal, so they must stay consecutive.
  const arrangeSignals = (form) => {
    const signals = form.querySelectorAll(".signals .signal");
    signals.forEach((signal, index) => {
      signal.querySelector("[data-number]").textContent = index + 1;
      signal.querySelectorAll("[name]").forEach((field) => {
        field.name = field.name.replace(/^signals\.\d+\./, `signals.${index}.`);
      });
      signal.querySelector("[data-remove-signal]").hidden = signals.length === 1;
      toggleOptionFields(signal);
    });
    form.querySelector("[data-add-signal]").disabled = signals.length >= maxSignals;
  };

  const addSignal = (form) => {
    const priorities = [...form.querySelectorAll(".signals [name$='.priority']")].map((field) => Number(field.value) || 0);
    const signal = form.querySelector("template").content.firstElementChild.cloneNode(true);
    signal.querySelector("[name$='.priority']").value = Math.max(0, ...priorities) + 1;
    form.querySelector(".signals").append(signal);
    arrangeSignals(form);
    signal.querySelector("[name$='.url']").focus();
  };

  document.addEventListener("click", (event) => {
    const form = event.target.closest(".channel-form");
    if (!form) return;

    if (event.target.closest("[data-add-signal]")) {
      addSignal(form);
    } else if (event.target.closest("[data-remove-signal]")) {
      event.target.closest(".signal").remove();
      arrangeSignals(form);
    }
  });

  document.addEventListener("htmx:afterSettle", () => {
    document.querySelectorAll(".channel-form").forEach(arrangeSignals);
  });

  // The alerts are at the top, which may be out of sight in a long form.
  document.addEventListener("htmx:afterSwap", (event) => {
    if (event.detail.target.id === "alerts") event.detail.target.scrollIntoView({ block: "nearest" });
  });

  // A logo that does not load is hidden. Image errors do not bubble.
  document.addEventListener("error", (event) => {
    if (event.target instanceof HTMLImageElement) event.target.remove();
  }, true);
})();
