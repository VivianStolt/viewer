document.addEventListener("DOMContentLoaded", () => {
  const toggleBtn = document.getElementById("toggle-filter-btn");
  const filterExpand = document.getElementById("filter-expand");

  toggleBtn.addEventListener("click", () => {
    const isCollapsed = filterExpand.getAttribute("data-collapsed") === "true";

    filterExpand.setAttribute("data-collapsed", !isCollapsed);
  });
});
