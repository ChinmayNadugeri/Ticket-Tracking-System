const auth = {
  get() {
    const token = localStorage.getItem("tts_token") || "";
    const role = localStorage.getItem("tts_role") || "";
    const department = localStorage.getItem("tts_department") || "";
    return { token, role, department };
  },
  set({ token, role, department }) {
    localStorage.setItem("tts_token", token);
    localStorage.setItem("tts_role", role);
    if (department) localStorage.setItem("tts_department", department);
    else localStorage.removeItem("tts_department");
  },
  clear() {
    localStorage.removeItem("tts_token");
    localStorage.removeItem("tts_role");
    localStorage.removeItem("tts_department");
  },
};

function decodeJwt(token) {
  try {
    const payload = token.split(".")[1];
    const json = atob(payload.replace(/-/g, "+").replace(/_/g, "/"));
    return JSON.parse(json);
  } catch {
    return null;
  }
}

async function api(path, { method = "GET", body, authRequired = true } = {}) {
  const headers = { "Content-Type": "application/json" };
  const { token } = auth.get();
  if (authRequired && token) headers.Authorization = `Bearer ${token}`;

  const res = await fetch(`/api${path}`, {
    method,
    headers,
    body: body ? JSON.stringify(body) : undefined,
  });

  const text = await res.text();
  let data = null;
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    data = text;
  }

  if (!res.ok) {
    const message =
      (data && data.error) ||
      (typeof data === "string" && data) ||
      `Request failed (${res.status})`;
    throw new Error(message);
  }

  return data;
}

function showNotice(el, message, type = "info") {
  el.textContent = message || "";
  el.classList.toggle("error", type === "error");
  el.hidden = !message;
}

function requireRole(expectedRole) {
  const { token, role } = auth.get();
  if (!token || role !== expectedRole) {
    window.location.href = "/login.html";
  }
}

function logout() {
  auth.clear();
  window.location.href = "/login.html";
}

