(function() {
	function filterLinks(query) {
		const links = document.querySelectorAll(".admin-dashboard-link");
		const sections = document.querySelectorAll(".admin-dashboard-section");
		const noResults = document.getElementById("admin-dashboard-no-results");
		const normalizedQuery = query.trim().toLowerCase();
		let visibleCount = 0;

		links.forEach(function(link) {
			const searchText = link.dataset.searchText || "";
			const matches = normalizedQuery === "" || searchText.includes(normalizedQuery);
			link.closest("li").classList.toggle("hidden", !matches);
			if (matches) {
				visibleCount++;
			}
		});

		sections.forEach(function(section) {
			const visibleItems = section.querySelectorAll("li:not(.hidden)");
			section.classList.toggle("hidden", visibleItems.length === 0);
		});

		if (noResults) {
			noResults.classList.toggle("hidden", visibleCount > 0 || normalizedQuery === "");
		}
	}

	function initAdminDashboardSearch() {
		const searchInput = document.getElementById("admin-dashboard-search");
		if (!searchInput) {
			return;
		}

		searchInput.addEventListener("input", function() {
			filterLinks(searchInput.value);
		});
	}

	if (document.readyState === "loading") {
		document.addEventListener("DOMContentLoaded", initAdminDashboardSearch);
	} else {
		initAdminDashboardSearch();
	}
})();