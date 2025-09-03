function getDefaultTheme() {
  return (
    localStorage.getItem("theme") ||
    (window.matchMedia("(prefers-color-scheme: light)") && "light") ||
    "dark"
  );
}

function button() {
  return document.querySelector("[data-theme-toggle]");
}

function getNewTheme(currentThemeSetting) {
  const newTheme = currentThemeSetting === "dark" ? "light" : "dark";
  return newTheme;
}

function processNewTheme(newTheme) {
  const newContext =
    newTheme === "dark" ? "Change to light theme" : "Change to dark theme";

  button().setAttribute("aria-label", newContext);

  document.querySelector("html").setAttribute("data-theme", newTheme);
  localStorage.setItem("theme", newTheme);
}

window.addEventListener("load", function () {
  setTimeout(function () {
    document.body.className = "";
  }, 200);

  let currentThemeSetting = getDefaultTheme();

  processNewTheme(currentThemeSetting);

  button().addEventListener("click", () => {
    currentThemeSetting = getNewTheme(currentThemeSetting);
    processNewTheme(currentThemeSetting);
  });
});
