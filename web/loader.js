// Starts the Go program. The page says so if it can't.
async function startGo(readyName, ready) {
  window[readyName] = ready;
  const go = new Go();
  try {
    const response = await fetch("app.wasm");
    if (!response.ok) throw new Error(response.status);
    const { instance } = await WebAssembly.instantiate(await response.arrayBuffer(), go.importObject);
    go.run(instance);
  } catch (error) {
    const note = document.createElement("p");
    note.className = "problem";
    note.textContent = "The program didn't load. Check your connection and refresh the page.";
    document.querySelector(".intro").append(note);
    console.error(error);
  }
}
