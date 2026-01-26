// static/js/app.js
(() => {
  const qs = (s, el = document) => el.querySelector(s);
  const qsa = (s, el = document) => Array.from(el.querySelectorAll(s));

  // Elements (expected IDs/classes; see HTML changes below)
  const form = qs("#filter-form");
  const manuSelect = qs("#manufacturer");
  const catSelect = qs("#category");
  const searchInput = qs("#search");
  const sortSelect = qs("#sort");
  const resetBtn = qs("#reset");
  const cards = qsa("[data-card]");

  // If template not updated yet, fail silently (no JS errors)
  if (!form || !manuSelect || !catSelect || cards.length === 0) return;

  // Read current query params to preserve state
  const params = new URLSearchParams(window.location.search);
  const setIfPresent = (el, key) => {
    const v = params.get(key);
    if (v !== null) el.value = v;
  };

  setIfPresent(manuSelect, "manufacturer");
  setIfPresent(catSelect, "category");
  if (searchInput) setIfPresent(searchInput, "q");
  if (sortSelect) setIfPresent(sortSelect, "sort");

  // Filtering logic
  const normalize = (s) => (s || "").toLowerCase().trim();

  function applyFilterAndSort() {
    const manuVal = manuSelect.value; // "" or id as string
    const catVal = catSelect.value;   // "" or id as string
    const q = searchInput ? normalize(searchInput.value) : "";
    const sortVal = sortSelect ? sortSelect.value : "";

    // Filter cards
    let visible = [];
    for (const card of cards) {
      const cardManu = card.getAttribute("data-manufacturer-id") || "";
      const cardCat = card.getAttribute("data-category-id") || "";
      const name = normalize(card.getAttribute("data-name") || "");
      const year = card.getAttribute("data-year") || "";

      const manuOk = !manuVal || manuVal === cardManu;
      const catOk = !catVal || catVal === cardCat;
      const qOk = !q || name.includes(q) || year.includes(q);

      const show = manuOk && catOk && qOk;
      card.style.display = show ? "" : "none";
      if (show) visible.push(card);
    }

    // Sort visible cards (by rearranging DOM order)
    if (sortVal) {
      const container = qs("#cards");
      if (!container) return;

      const getYear = (c) => Number(c.getAttribute("data-year") || "0");
      const getName = (c) => (c.getAttribute("data-name") || "").toLowerCase();

      const sorter = {
        "year-desc": (a, b) => getYear(b) - getYear(a),
        "year-asc": (a, b) => getYear(a) - getYear(b),
        "name-asc": (a, b) => getName(a).localeCompare(getName(b)),
        "name-desc": (a, b) => getName(b).localeCompare(getName(a)),
      }[sortVal];

      if (sorter) {
        visible.sort(sorter);
        for (const c of visible) container.appendChild(c);
      }
    }

    // Update URL (no reload)
    const next = new URLSearchParams();

    if (manuSelect.value) next.set("manufacturer", manuSelect.value);
    if (catSelect.value) next.set("category", catSelect.value);
    if (searchInput && searchInput.value.trim()) next.set("q", searchInput.value.trim());
    if (sortSelect && sortSelect.value) next.set("sort", sortSelect.value);

    const newUrl = `${window.location.pathname}${next.toString() ? "?" + next.toString() : ""}`;
    window.history.replaceState({}, "", newUrl);
  }

  // Events
  form.addEventListener("submit", (e) => {
    e.preventDefault(); // stop reload
    applyFilterAndSort();
  });

  manuSelect.addEventListener("change", applyFilterAndSort);
  catSelect.addEventListener("change", applyFilterAndSort);

  if (searchInput) {
    searchInput.addEventListener("input", () => {
      // small debounce
      window.clearTimeout(searchInput.__t);
      searchInput.__t = window.setTimeout(applyFilterAndSort, 150);
    });
  }

  if (sortSelect) {
    sortSelect.addEventListener("change", applyFilterAndSort);
  }

  if (resetBtn) {
    resetBtn.addEventListener("click", (e) => {
      e.preventDefault();
      manuSelect.value = "";
      catSelect.value = "";
      if (searchInput) searchInput.value = "";
      if (sortSelect) sortSelect.value = "";
      applyFilterAndSort();
    });
  }

  // Initial apply (so URL state is reflected)
  applyFilterAndSort();
})();
document.addEventListener("DOMContentLoaded", () => {
  const compareBtn = document.getElementById("compareBtn");
  const compareChecks = Array.from(document.querySelectorAll(".compare-input"));

  if (!compareBtn || compareChecks.length === 0) return;

  const updateCompareButton = () => {
    const selectedCount = compareChecks.filter(c => c.checked).length;

    // You asked: colorful when at least one selected
    const enabled = selectedCount >= 1;

    compareBtn.disabled = !enabled;
    compareBtn.setAttribute("aria-disabled", String(!enabled));
  };

  compareChecks.forEach(c => c.addEventListener("change", updateCompareButton));
  updateCompareButton();
});
