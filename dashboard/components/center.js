export function bell(n) {
  let b = document.createElement("output");
  b.textContent = "🔔 " + n;
  return b;
}
export async function center(root, call, ar = true) {
  const items = await call("notifications"),
    count = await call("notifications/unread-count");
  const t = (a, b) => (ar ? a : b);
  const search = document.createElement("input");
  search.placeholder = t("بحث", "Search");
  const list = document.createElement("div");
  const btn = (title, path, data = {}, method = "POST") => {
    let b = document.createElement("button");
    b.textContent = title;
    b.onclick = async () => {
      try {
        await call(path, data, method);
        await center(root, call, ar);
      } catch {
        b.textContent = t("تعذر الاتصال", "Offline");
      }
    };
    return b;
  };
  root.replaceChildren(
    bell(count.count),
    search,
    btn(t("قراءة الكل", "Read all"), "notifications/read-all"),
    btn(
      t("كتم ساعة", "Mute 1h"),
      "preferences",
      { locale: ar ? "ar" : "en", seconds: 3600 },
      "PUT",
    ),
    btn(
      t("إلغاء الكتم", "Unmute"),
      "preferences",
      { locale: ar ? "ar" : "en", seconds: 0 },
      "PUT",
    ),
    list,
  );
  search.oninput = () => {
    list.replaceChildren();
    for (let i of items.filter((i) => i.kind.includes(search.value))) {
      let row = document.createElement("article");
      row.className = "line";
      row.textContent =
        i.kind + " · " + new Date(i.created).toLocaleString(ar ? "ar" : "en");
      if (!i.seen)
        row.append(
          btn(
            t("تحديد كمقروء", "Mark read"),
            "notifications/" + i.id + "/read",
          ),
        );
      list.append(row);
    }
  };
  search.oninput();
}
