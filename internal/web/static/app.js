const form = document.getElementById("report-form");
const logoutForm = document.getElementById("logout-form");
const statusEl = document.getElementById("status");
const resultEl = document.getElementById("result");

if (logoutForm) {
  logoutForm.addEventListener("submit", async (event) => {
    event.preventDefault();
    await fetch("/auth/logout", { method: "POST" });
    window.location.reload();
  });
}

if (form) {
  form.addEventListener("submit", async (event) => {
    event.preventDefault();

    const address = document.getElementById("address").value.trim();
    if (!address) {
      setStatus("住所を入力してください。", true);
      return;
    }

    setStatus("住所を解決して、Copilot SDK と MLIT データからレポートを作成しています。少し待ってください。", false);
    resultEl.hidden = true;

    try {
      const response = await fetch("/api/report", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({ address }),
      });

      const payload = await response.json();
      if (!response.ok) {
        throw new Error(payload.error || "レポート生成に失敗しました。");
      }

      renderReport(payload.report);
      setStatus("レポートを作成しました。", false);
    } catch (error) {
      setStatus(error.message, true);
    }
  });
}

function setStatus(message, isError) {
  statusEl.textContent = message;
  statusEl.className = isError ? "status error" : "status ok";
}

function renderReport(report) {
  document.getElementById("result-report-name").textContent = report.englishName || "";
  document.getElementById("result-title").textContent = report.title || "";
  document.getElementById("result-subtitle").textContent = report.subtitle || "";
  document.getElementById("result-address").textContent = report.resolvedAddress || report.address || "";
  document.getElementById("result-coordinates").textContent = formatCoordinates(report.coordinates);
  renderMarkdown(document.getElementById("report-markdown"), report.markdown || "");
  renderList(document.getElementById("sources"), report.sources || []);
  renderList(document.getElementById("disclaimers"), report.disclaimers || []);

  resultEl.hidden = false;
}

function renderMarkdown(container, markdown) {
  container.innerHTML = markdownToHtml(markdown);
}

function renderList(container, items) {
  container.innerHTML = "";
  items.forEach((item) => {
    const li = document.createElement("li");
    li.textContent = item;
    container.appendChild(li);
  });
}

function formatCoordinates(coordinates) {
  if (!coordinates) {
    return "";
  }
  return `lat ${Number(coordinates.lat).toFixed(6)} / lon ${Number(coordinates.lon).toFixed(6)}`;
}

function markdownToHtml(markdown) {
  const lines = String(markdown || "").replace(/\r\n/g, "\n").split("\n");
  const html = [];
  let paragraph = [];
  let listItems = [];
  let codeLines = [];
  let inCode = false;

  function flushParagraph() {
    if (paragraph.length === 0) {
      return;
    }
    html.push(`<p>${renderInline(paragraph.join(" "))}</p>`);
    paragraph = [];
  }

  function flushList() {
    if (listItems.length === 0) {
      return;
    }
    html.push(`<ul>${listItems.join("")}</ul>`);
    listItems = [];
  }

  function flushCode() {
    if (!inCode) {
      return;
    }
    html.push(`<pre><code>${escapeHtml(codeLines.join("\n"))}</code></pre>`);
    codeLines = [];
    inCode = false;
  }

  for (const rawLine of lines) {
    const line = rawLine.trimEnd();

    if (line.startsWith("```")) {
      flushParagraph();
      flushList();
      if (inCode) {
        flushCode();
      } else {
        inCode = true;
        codeLines = [];
      }
      continue;
    }

    if (inCode) {
      codeLines.push(rawLine);
      continue;
    }

    const trimmed = line.trim();
    if (!trimmed) {
      flushParagraph();
      flushList();
      continue;
    }

    const heading = trimmed.match(/^(#{1,6})\s+(.*)$/);
    if (heading) {
      flushParagraph();
      flushList();
      const level = Math.min(heading[1].length, 6);
      html.push(`<h${level}>${renderInline(heading[2])}</h${level}>`);
      continue;
    }

    const bullet = trimmed.match(/^[-*]\s+(.*)$/);
    if (bullet) {
      flushParagraph();
      listItems.push(`<li>${renderInline(bullet[1])}</li>`);
      continue;
    }

    const ordered = trimmed.match(/^\d+\.\s+(.*)$/);
    if (ordered) {
      flushParagraph();
      listItems.push(`<li>${renderInline(ordered[1])}</li>`);
      continue;
    }

    const quote = trimmed.match(/^>\s?(.*)$/);
    if (quote) {
      flushParagraph();
      flushList();
      html.push(`<blockquote><p>${renderInline(quote[1])}</p></blockquote>`);
      continue;
    }

    paragraph.push(trimmed);
  }

  flushParagraph();
  flushList();
  flushCode();
  return html.join("");
}

function renderInline(text) {
  let escaped = escapeHtml(text);
  escaped = escaped.replace(/`([^`]+)`/g, "<code>$1</code>");
  escaped = escaped.replace(/\*\*([^*]+)\*\*/g, "<strong>$1</strong>");
  escaped = escaped.replace(/\*([^*]+)\*/g, "<em>$1</em>");
  escaped = escaped.replace(/\[([^\]]+)\]\((https?:\/\/[^)\s]+)\)/g, '<a href="$2" target="_blank" rel="noreferrer">$1</a>');
  return escaped;
}

function escapeHtml(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;")
    .replaceAll("'", "&#39;");
}
