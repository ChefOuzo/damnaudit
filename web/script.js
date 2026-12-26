(() => {
  const tabs = [...document.querySelectorAll("[data-view]")];
  const panels = [...document.querySelectorAll("[data-panel]")];

  const showPanel = (view) => {
    tabs.forEach((tab) => {
      const active = tab.dataset.view === view;
      tab.classList.toggle("is-active", active);
      tab.setAttribute("aria-pressed", String(active));
    });
    panels.forEach((panel) => {
      const active = panel.dataset.panel === view;
      panel.classList.toggle("is-hidden", !active);
      panel.setAttribute("aria-hidden", String(!active));
    });
  };

  tabs.forEach((tab) => tab.addEventListener("click", () => showPanel(tab.dataset.view)));
})();
