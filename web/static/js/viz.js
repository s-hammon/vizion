function initChart() {
  const svg = d3.select("#interactive-chart");
  const filterInput = document.getElementById("y-axis-filter");
  const filterValueSpan = document.getElementById("filter-value");

  if (!svg.node()) {
    return;
  }

  function applyFilter() {
    const maxValue = filterInput.value;
    filterValueSpan.textContent = maxValue;

    svg.selectAll(".bar").each(function() {
      const bar = d3.select(this);
      const barValue = bar.attr("data-value");

      if (parseInt(barValue) > maxValue) {
        bar.style("display", "none");
      } else {
        bar.style("display", "initial");
      }
    });
  }

  filterInput.addEventListener("input", applyFilter);

  svg.selectAll(".bar")
    .on("mouseover", function() {
      d3.select(this).style("fill", "#dca561"); // autumnYellow
    })
    .on("mouseout", function() {
      d3.select(this).style("fill", "#7E9CD8"); // crystalBlue
    });

  console.log("viz.js has made the chart interactive!");
}
