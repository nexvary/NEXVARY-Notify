const el = (tag, text = "") => {
  const n = document.createElement(tag);
  n.textContent = text;
  return n;
};
export const badge = (n) => el("output", String(n));
export function bell(n) {
  let b = el("span", "🔔 ");
  b.append(badge(n));
  return b;
}
export function toast(text) {
  const n = el("p", text);
  n.setAttribute("role", "status");
  return n;
}
export function dropdown(label, child) {
  const n = el("details");
  n.append(el("summary", label), child);
  return n;
}
export function history(items, ar, mark, open) {
  const box = el("div"),
    groups = new Map();
  for (let i of items) {
    let label =
      new Date(i.created).toLocaleDateString(ar ? "ar" : "en") +
      " · " +
      (i.group_key || i.kind);
    if (!groups.has(label)) {
      const n = el("section");
      n.append(el("h2", label));
      box.append(n);
      groups.set(label, n);
    }
    const row = el("div");
    row.className = "line";
    row.append(
      el("strong", i.title),
      el("small", new Date(i.created).toLocaleTimeString(ar ? "ar" : "en")),
    );
    if (i.action === "open" && open) {
      let b = el("button", ar ? "فتح" : "Open");
      b.onclick = () => open(i.kind, i.resource);
      row.append(b);
    }
    if (!i.seen) {
      let b = el("button", ar ? "تحديد كمقروء" : "Mark read");
      b.onclick = () => mark(i);
      row.append(b);
    }
    groups.get(label).append(row);
  }
  return box;
}
export function preferences(ar, run) {
  const box = el("div");
  for (const seconds of [3600, 0]) {
    let b = el(
      "button",
      seconds ? (ar ? "كتم ساعة" : "Mute 1h") : ar ? "إلغاء الكتم" : "Unmute",
    );
    b.onclick = () =>
      run("preferences", { locale: ar ? "ar" : "en", seconds }, "PUT");
    box.append(b);
  }
  return dropdown(ar ? "التفضيلات" : "Preferences", box);
}
export async function center(root, call, ar = true, open) {
  let items = [],
    offset = 0,
    busy = false;
  const t = (a, b) => (ar ? a : b),
    search = el("input"),
    list = el("div"),
    status = toast(""),
    counter = el("span"),
    bar = el("div");
  bar.className = "line";
  search.placeholder = t("بحث", "Search");
  search.ariaLabel = search.placeholder;
  const unread = el("input");
  unread.type = "checkbox";
  const label = el("label", t("غير مقروء", "Unread"));
  label.append(unread);
  const all = el("button", t("قراءة الكل", "Read all")),
    more = el("button", t("المزيد", "More")),
    back = el("button", t("السابق", "Previous"));
  function draw() {
    let filtered = items.filter(
      (i) =>
        (!unread.checked || !i.seen) &&
        (i.kind + " " + i.title)
          .toLowerCase()
          .includes(search.value.toLowerCase()),
    );
    list.replaceChildren(
      history(
        filtered,
        ar,
        (i) => run("notifications/" + i.id + "/read"),
        open,
      ),
    );
    if (!filtered.length)
      list.append(el("p", t("لا توجد نتائج", "No results")));
    more.disabled = items.length < 50;
    back.disabled = !offset;
  }
  async function refresh() {
    if (busy) return;
    busy = true;
    try {
      const [rows, n] = await Promise.all([
        call("notifications?offset=" + offset),
        call("notifications/unread-count"),
      ]);
      if (
        JSON.stringify(rows) !== JSON.stringify(items) ||
        !list.children.length
      ) {
        items = rows;
        draw();
      }
      counter.replaceChildren(bell(n.count));
      status.textContent = t("متصل", "Connected");
    } catch {
      status.textContent = t("تعذر الاتصال", "Offline");
      items = [];
      counter.replaceChildren();
      draw();
    } finally {
      busy = false;
    }
  }
  async function run(path, data = {}, method = "POST") {
    try {
      await call(path, data, method);
      await refresh();
    } catch {
      status.textContent = t("فشل الحفظ", "Save failed");
    }
  }
  search.oninput = unread.onchange = draw;
  all.onclick = () => run("notifications/read-all");
  more.onclick = () => {
    offset += 50;
    refresh();
  };
  back.onclick = () => {
    offset = Math.max(0, offset - 50);
    refresh();
  };
  bar.append(counter, search, label, all, preferences(ar, run));
  root.replaceChildren(bar, status, list, back, more);
  await refresh();
  const timer = setInterval(() => {
    if (!root.isConnected) clearInterval(timer);
    else if (!document.hidden) refresh();
  }, 10000);
  return () => clearInterval(timer);
}
