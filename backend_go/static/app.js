const queryForm = document.getElementById("queryForm");
const queryInput = document.getElementById("queryInput");
const results = document.getElementById("results");
const resultMeta = document.getElementById("resultMeta");
const historyList = document.getElementById("historyList");
const imageGrid = document.getElementById("imageGrid");
const imageCount = document.getElementById("imageCount");
const statusBadge = document.getElementById("statusBadge");
const refreshHistoryButton = document.getElementById("refreshHistoryButton");
const clearImagesButton = document.getElementById("clearImagesButton");
const submitButton = document.getElementById("submitButton");
const exampleButtons = document.querySelectorAll(".example-button");

function setStatus(text, type = "idle") {
  statusBadge.textContent = text;
  statusBadge.className = `status ${type}`;
}

function setLoadingState(isLoading) {
  submitButton.disabled = isLoading;
  refreshHistoryButton.disabled = isLoading;
  queryInput.readOnly = isLoading;
  queryForm.setAttribute("aria-busy", String(isLoading));
}

function escapeHtml(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}

function formatDate(value) {
  return new Date(value).toLocaleString("es-MX", {
    dateStyle: "short",
    timeStyle: "short",
  });
}

function renderResults(rows) {
  if (!Array.isArray(rows) || rows.length === 0) {
    results.className = "results empty";
    results.textContent = "La consulta no devolvio filas.";
    resultMeta.textContent = "0 resultados";
    return;
  }

  const columns = Object.keys(rows[0]);
  const head = columns.map((column) => `<th>${escapeHtml(column)}</th>`).join("");
  const body = rows
    .map((row) => {
      const cells = columns
        .map((column) => `<td>${escapeHtml(row[column] ?? "")}</td>`)
        .join("");
      return `<tr>${cells}</tr>`;
    })
    .join("");

  results.className = "results";
  results.innerHTML = `
    <div class="table-wrap">
      <table>
        <thead><tr>${head}</tr></thead>
        <tbody>${body}</tbody>
      </table>
    </div>
  `;
  resultMeta.textContent = `${rows.length} resultado(s)`;
}

function renderHistory(entries) {
  if (!Array.isArray(entries) || entries.length === 0) {
    historyList.className = "history-list empty";
    historyList.textContent = "No hay comandos registrados.";
    return;
  }

  historyList.className = "history-list";
  historyList.innerHTML = entries
    .map((entry) => {
      const statusClass = entry.status === "success" ? "success" : "error";
      return `
        <article class="history-item">
          <div class="history-top">
            <span class="pill ${statusClass}">${escapeHtml(entry.status)}</span>
            <span class="count">${escapeHtml(formatDate(entry.executedAt))}</span>
          </div>
          <p class="history-query">${escapeHtml(entry.query)}</p>
          <p class="history-message">${escapeHtml(entry.message || "Sin detalle")}</p>
        </article>
      `;
    })
    .join("");
}

function renderImages(images, emptyMessage = "No se encontraron imagenes para esta consulta.") {
  if (!Array.isArray(images) || images.length === 0) {
    imageCount.textContent = "0 coincidencias";
    imageGrid.className = "image-grid empty";
    imageGrid.textContent = emptyMessage;
    return;
  }

  imageCount.textContent = `${images.length} coincidencia(s)`;
  imageGrid.className = "image-grid";
  imageGrid.innerHTML = images
    .map(
      (image) => `
        <figure class="image-card">
          <img src="${encodeURI(image.url)}" alt="${escapeHtml(image.name)}" loading="lazy">
          <figcaption class="image-caption">${escapeHtml(image.name)}</figcaption>
        </figure>
      `
    )
    .join("");
}

function syncImagesWithResults(rows) {
  if (!Array.isArray(rows) || rows.length === 0) {
    renderImages([], "La consulta no devolvio filenames para mostrar.");
    return;
  }

  const filenames = [
    ...new Set(
      rows
        .map((row) => row.filename)
        .filter((value) => typeof value === "string" && value.trim() !== "")
    ),
  ];

  if (filenames.length === 0) {
    renderImages([], "Incluye la columna filename en tu SELECT para ver imagenes.");
    return;
  }

  renderImages(
    filenames.map((name) => ({
      name,
      url: `/assets/images/${name}`,
    }))
  );
}

async function loadHistory() {
  const response = await fetch("/history");
  if (!response.ok) {
    throw new Error("No se pudo cargar el historial");
  }
  const data = await response.json();
  renderHistory(data);
}

function applyExampleQuery(event) {
  const { query } = event.currentTarget.dataset;
  queryInput.value = query;
  queryInput.focus();
  queryInput.setSelectionRange(queryInput.value.length, queryInput.value.length);
}

async function runQuery(event) {
  event.preventDefault();
  const query = queryInput.value.trim();

  if (!query) {
    setStatus("Consulta vacia", "error");
    return;
  }

  setStatus("Ejecutando...", "loading");
  resultMeta.textContent = "Procesando consulta...";
  setLoadingState(true);

  try {
    const response = await fetch("/query", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({ query }),
    });

    const data = await response.json();

    if (!response.ok) {
      throw new Error(data.error || "No se pudo ejecutar la consulta");
    }

    renderResults(data);
    syncImagesWithResults(data);
    setStatus("Consulta exitosa", "success");
  } catch (error) {
    results.className = "results empty";
    results.textContent = error.message;
    resultMeta.textContent = "Error en la consulta";
    renderImages([], "No se pudieron cargar imagenes por el error en la consulta.");
    setStatus("Error", "error");
  } finally {
    try {
      await loadHistory();
    } catch (error) {
      setStatus("Historial no disponible", "error");
      historyList.className = "history-list empty";
      historyList.textContent = error.message;
    }
    setLoadingState(false);
  }
}

function clearImages() {
  renderImages([], "Ejecuta una consulta que devuelva la columna filename para ver imagenes.");
}

queryForm.addEventListener("submit", runQuery);
refreshHistoryButton.addEventListener("click", loadHistory);
clearImagesButton.addEventListener("click", clearImages);
exampleButtons.forEach((button) => button.addEventListener("click", applyExampleQuery));

loadHistory().catch((error) => {
  setStatus("Carga parcial", "error");
  historyList.className = "history-list empty";
  historyList.textContent = error.message;
});
