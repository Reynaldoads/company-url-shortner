document.addEventListener("DOMContentLoaded", () => {
  const urlInput = document.querySelector(".input-group input");
  const shortenBtn = document.querySelector(".shorten-url-btn");
  const shortenedUrl = document.querySelector(".shortener-container input");
  const copyBtn = document.querySelector(".shortener-container button");
  const message = document.querySelector(".message");

  const API_URL = "http://localhost/api/entry";

  shortenBtn.addEventListener("click", async () => {
    const longUrl = urlInput.value.trim();

    if (!longUrl) {
      showMessage("Por favor, insira uma URL válida.", "error");
      return;
    }

    try {
      const response = await fetch(API_URL, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ long_url: longUrl }),
      });

      if (!response.ok) {
        throw new Error("Erro ao encurtar a URL");
      }

      const data = await response.json();
      shortenedUrl.value = `http://glo.bo/${data.short_url_key}`;
      copyBtn.disabled = false;

      showMessage("URL encurtada com sucesso!", "success");
    } catch (error) {
      showMessage("Erro ao encurtar a URL. Tente novamente.", "error");
      console.error(error);
    }
  });

  copyBtn.addEventListener("click", () => {
    navigator.clipboard
      .writeText(shortenedUrl.value)
      .then(() => {
        showMessage("URL copiada para a área de transferência!", "success");
      })
      .catch(() => {
        showMessage("Erro ao copiar a URL.", "error");
      });
  });

  function showMessage(msg, type) {
    message.textContent = msg;
    message.style.color = type === "error" ? "red" : "green";
  }
});
