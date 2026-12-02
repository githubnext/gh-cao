const stepIds = [
  "step-1---open-the-dashboard",
  "step-2---set-up-local-cao",
  "step-3---add-repositories-to-monitor",
  "step-4---watch-the-overview",
];

export function enableOnboardingSteps() {
  const marker = document.querySelector<HTMLElement>("[data-onboarding-steps]");
  const content = marker?.parentElement;
  if (!marker || !content || marker.dataset.ready) return;

  const headings = stepIds.map(id => document.getElementById(id));
  const boundaries = headings.map(heading => heading?.closest(".sl-heading-wrapper") ?? heading);
  const end = document.getElementById("optional---add-a-workflow")?.closest(".sl-heading-wrapper");
  if (!end || end.parentElement !== content || boundaries.some(node => node?.parentElement !== content)) return;
  const children = [...content.children];
  const starts = boundaries.map(node => children.indexOf(node!));
  const stop = children.indexOf(end);
  if (starts.some((start, index) => start <= (starts[index - 1] ?? children.indexOf(marker))) || stop <= starts.at(-1)!) return;

  marker.dataset.ready = "true";
  const panels = starts.map((start, index) => {
    const panel = document.createElement("section");
    panel.className = "onboarding-step-panel";
    panel.setAttribute("aria-labelledby", stepIds[index]);
    children[start].before(panel);
    panel.append(...children.slice(start, starts[index + 1] ?? stop));
    return panel;
  });

  let active = Math.max(0, stepIds.indexOf(location.hash.slice(1)));
  let showAll = false;
  const focusHeading = (index: number) => {
    const heading = headings[index];
    if (!heading) return;
    heading.tabIndex = -1;
    heading.focus({ preventScroll: true });
    heading.scrollIntoView();
  };
  const makeNav = (atEnd = false) => {
    const nav = document.createElement("nav");
    nav.className = "onboarding-steps-nav";
    nav.setAttribute("aria-label", "Onboarding steps");
    const progress = document.createElement("span");
    const back = document.createElement("a");
    const next = document.createElement("a");
    const toggle = document.createElement("button");
    back.textContent = "Back";
    next.textContent = "Next";
    toggle.type = "button";
    toggle.addEventListener("click", () => {
      showAll = !showAll;
      render();
      if (atEnd) focusHeading(showAll ? (active + 1) % panels.length : active);
    });
    nav.append(progress, back, next, toggle);
    return { nav, progress, back, next, toggle };
  };
  const top = makeNav();
  const bottom = makeNav(true);
  panels[0].before(top.nav);
  end.before(bottom.nav);

  const render = () => {
    panels.forEach((panel, index) => {
      if (showAll || index === active) panel.removeAttribute("hidden");
      else panel.setAttribute("hidden", "until-found");
    });
    for (const { progress, back, next, toggle } of [top, bottom]) {
      progress.textContent = showAll ? "All steps" : `Step ${active + 1} of ${panels.length}`;
      back.hidden = showAll || active === 0;
      back.href = `#${stepIds[active - 1] ?? stepIds[0]}`;
      next.hidden = showAll;
      next.textContent = active === panels.length - 1 ? "Optional: Add a workflow" : "Next";
      next.href = `#${stepIds[active + 1] ?? "optional---add-a-workflow"}`;
      toggle.textContent = showAll ? "Show one step at a time" : "Show all steps";
    }
  };

  const followHash = (focus: boolean) => {
    const index = stepIds.indexOf(location.hash.slice(1));
    if (index < 0 && location.hash) return;
    active = Math.max(0, index);
    render();
    const heading = headings[active];
    if (index < 0 || !heading) return;
    if (focus) focusHeading(active);
    else heading.scrollIntoView();
  };

  panels.forEach((panel, index) => panel.addEventListener("beforematch", () => {
    if (showAll || index === active) return;
    active = index;
    history.replaceState(history.state, "", `#${stepIds[index]}`);
    render();
  }));

  render();
  if (stepIds.includes(location.hash.slice(1))) requestAnimationFrame(() => followHash(false));
  const onHashChange = () => followHash(true);
  window.addEventListener("hashchange", onHashChange);
  document.addEventListener("astro:before-swap", () => {
    window.removeEventListener("hashchange", onHashChange);
  }, { once: true });
}
