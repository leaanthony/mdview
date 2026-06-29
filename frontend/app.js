// mdview frontend logic: theme switching (persisted) and opening external links
// in the system browser. Everything else is plain rendered HTML from the server.
(function () {
  "use strict";

  var root = document.documentElement;
  var link = document.getElementById("mdv-theme");
  var select = document.getElementById("mdv-theme-select");

  function activeTheme() {
    return root.getAttribute("data-theme");
  }

  function applyTheme(id) {
    root.setAttribute("data-theme", id);
    link.setAttribute("href", "/_mdview/themes/" + id + ".css");
    try {
      localStorage.setItem("mdv-theme", id);
    } catch (e) { /* private mode: keep it for this session only */ }
  }

  if (select) {
    select.value = activeTheme();
    select.addEventListener("change", function () {
      applyTheme(select.value);
    });
  }

  // Cycle themes with the "t" key for quick comparison.
  document.addEventListener("keydown", function (e) {
    if (e.key !== "t" || e.metaKey || e.ctrlKey || e.altKey) return;
    var tag = (e.target.tagName || "").toLowerCase();
    if (tag === "input" || tag === "select" || tag === "textarea") return;
    var ids = Array.prototype.map.call(select.options, function (o) { return o.value; });
    var next = ids[(ids.indexOf(activeTheme()) + 1) % ids.length];
    if (select) select.value = next;
    applyTheme(next);
  });

  // Open http(s) links in the user's browser rather than navigating the webview.
  document.addEventListener("click", function (e) {
    var a = e.target.closest ? e.target.closest("a") : null;
    if (!a) return;
    var href = a.getAttribute("href") || "";
    if (/^https?:\/\//i.test(href)) {
      e.preventDefault();
      import("/wails/runtime.js")
        .then(function (rt) { return rt.Browser.OpenURL(href); })
        .catch(function () { window.open(href, "_blank"); });
    }
  });
})();
