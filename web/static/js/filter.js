document.addEventListener("DOMContentLoaded", () => {
    const toggleBtn = document.getElementById("toggle-filter-btn");
    const filterExpand = document.getElementById("filter-expand");

    toggleBtn.addEventListener("click", () => {
        const isCollapsed =
            filterExpand.getAttribute("data-collapsed") === "true";
            

        filterExpand.setAttribute("data-collapsed", !isCollapsed);
        toggleBtn.classList.toggle("is-open", isCollapsed);
    });
});

document.addEventListener("DOMContentLoaded", () => {
    const dropdownToggles =
        document.querySelectorAll(".dropdown-toggle");

    dropdownToggles.forEach((btn) => {
        btn.addEventListener("click", (e) => {
            e.preventDefault();
            const menu = btn.nextElementSibling;

            document
                .querySelectorAll(".dropdown-menu")
                .forEach((m) => {
                    if (m !== menu) m.classList.add("hidden");
                });
            document
                .querySelectorAll(".dropdown-toggle")
                .forEach((b) => {
                    if (b !== btn) b.classList.remove("active");
                });

            menu.classList.toggle("hidden");
            btn.classList.toggle("active");
        });
    });

    document.addEventListener("click", (e) => {
        if (!e.target.closest(".relative")) {
            document
                .querySelectorAll(".dropdown-menu")
                .forEach((m) => m.classList.add("hidden"));
            document
                .querySelectorAll(".dropdown-toggle")
                .forEach((b) => b.classList.remove("active"));
        }
    });

    const slider = document.getElementById("hp-slider");
    if (slider) {
        const minThumb = slider.querySelector(".thumb-min");
        const maxThumb = slider.querySelector(".thumb-max");
        const track = slider.querySelector(".custom-slider-track");
        const minInput = document.getElementById("min_hp");
        const maxInput = document.getElementById("max_hp");
        const minLabel = document.getElementById("hp-min-label");
        const maxLabel = document.getElementById("hp-max-label");

        let minVal = 0;
        let maxVal = 1000;
        const maxLimit = 1000; // Maksimiarvo

        function updateSlider() {
            const minPercent = (minVal / maxLimit) * 100;
            const maxPercent = (maxVal / maxLimit) * 100;

            minThumb.style.left = minPercent + "%";
            maxThumb.style.left = maxPercent + "%";
            track.style.left = minPercent + "%";
            track.style.width = maxPercent - minPercent + "%";

            minLabel.innerText = minVal;
            maxLabel.innerText = maxVal;
            minInput.value = minVal;
            maxInput.value = maxVal;

            minInput.dispatchEvent(
                new Event("change", { bubbles: true }),
            );
        }

        function handleDrag(thumb, isMin) {
            thumb.onmousedown = function (event) {
                event.preventDefault();
                document.onmousemove = function (e) {
                    const rect = slider.getBoundingClientRect();
                    let percent =
                        (e.clientX - rect.left) / rect.width;
                    percent = Math.max(0, Math.min(1, percent));
                    let val = Math.round(percent * maxLimit);

                    if (isMin) {
                        minVal = Math.min(val, maxVal - 10);
                    } else {
                        maxVal = Math.max(val, minVal + 10);
                    }
                    updateSlider();
                };
                document.onmouseup = function () {
                    document.onmousemove = null;
                    document.onmouseup = null;
                };
            };
        }

        handleDrag(minThumb, true);
        handleDrag(maxThumb, false);
        updateSlider();
    }
});

document.addEventListener("DOMContentLoaded", () => {
    const sentinel = document.getElementById("sentinel");
    const head = document.getElementById("head");

    if (!sentinel || !head) return;

    const observer = new IntersectionObserver(
        ([entry]) => {
            if (entry.isIntersecting) {
                head.classList.remove("is-sticky");
            } else {
                head.classList.add("is-sticky");
            }
        },
        {
            threshold: 0
        }
    );

    observer.observe(sentinel);
});

// Estä "-" merkki
document.addEventListener("keydown", function (e) {
    if (
        (e.target.name === "min_year" || e.target.name === "max_year") &&
        e.key === "-"
    ) {
        e.preventDefault();
    }
});

document.addEventListener("change", function (e) {
    if (e.target.name !== "min_year" && e.target.name !== "max_year") return;

    const min = Number(document.querySelector("[name='min_year']").value);
    const max = Number(document.querySelector("[name='max_year']").value);

    if (min > max) {
        alert("Maksimi tulee olla suurempi kuin minimi arvo");
    }
});