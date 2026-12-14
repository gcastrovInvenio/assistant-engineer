// Set the theme before the first paint, so the page never flashes light.
(function () {
  var saved = window.AE_THEME || null;
  try { saved = saved || localStorage.getItem("ae-theme"); } catch (e) {}
  var dark = saved ? saved === "dark" : matchMedia("(prefers-color-scheme: dark)").matches;
  document.documentElement.dataset.theme = dark ? "dark" : "light";
})();
