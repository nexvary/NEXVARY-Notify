import { inbox } from "./components/user.js";
import { center } from "./components/center.js";
const el = (id) => document.getElementById(id);
let ar = true, call;
const t = (a, b) => (ar ? a : b);
const form = document.querySelector("form"), root = el("view");
function node(tag, text = "", cls = "") {
    const x = document.createElement(tag);
    x.textContent = text;
    x.className = cls;
    return x;
}
function button(title, fn) {
    let b = node("button", title);
    b.onclick = fn;
    return b;
}
async function render() {
    document.documentElement.dir = ar ? "rtl" : "ltr";
    document.documentElement.lang = ar ? "ar" : "en";
    el("lang").textContent = t("English", "العربية");
    el("mode").ariaLabel = t("تغيير المظهر", "Theme");
    el("login").textContent = t("دخول", "Sign in");
    el("token").placeholder = t("رمز الدخول", "Access token");
    el("token").ariaLabel = el("token").placeholder;
    el("role").ariaLabel = t("الدور", "Role");
    el("role").children[0].textContent = t("الإدارة", "Admin");
    el("role").children[1].textContent = t("المستخدم", "User");
    if (!call)
        return;
    try {
        let admin = el("role").value === "admin";
        let x = await call(admin ? "overview" : "devices");
        form.hidden = true;
        el("msg").textContent = "";
        let top = node("div", "", "line"), actions = node("div", "", "line"), heading = node("div");
        heading.append(node("h1", t(admin ? "نظرة عامة" : "مركز الإشعارات", admin ? "Overview" : "Notification center")));
        actions.append(button(t("تحديث", "Refresh"), render), button(t("خروج", "Exit"), () => location.reload()));
        top.append(heading, actions);
        root.replaceChildren(top);
        if (!admin) {
            let pane = node("article");
            root.append(pane);
            await center(pane, call, ar);
            return;
        }
        heading.append(node("p", [x.org, x.product, x.environment].join("   /   ")));
        actions.prepend(button(t("تصدير", "Export"), () => {
            let a = document.createElement("a");
            a.download = "overview.json";
            a.href = URL.createObjectURL(new Blob([JSON.stringify(x)]));
            a.click();
            URL.revokeObjectURL(a.href);
        }));
        const m = x.metrics, g = node("div", "", "grid");
        for (let [k, label] of Object.entries({
            total: "إجمالي الإشعارات",
            accepted: "قبول داخل التطبيق",
            acknowledged: "تأكيد الجهاز",
            read: "تمت القراءة",
            devices: "الأجهزة النشطة",
        })) {
            let c = node("article");
            c.append(node("p", t(label, k)), node("b", String(m[k] ?? x.devices)));
            g.append(c);
        }
        let pair = node("div", "", "pair"), jobs = node("article"), lat = node("article");
        let table = node("table");
        jobs.append(node("h2", t("حالة القنوات", "Channels")), table);
        function row(table, fields, tag = "td") {
            let tr = node("tr");
            for (let v of fields)
                tr.append(node(tag, String(v)));
            table.append(tr);
        }
        row(table, ar ? ["القناة", "الحالة", "العدد"] : ["Channel", "State", "Count"], "th");
        for (let j of x.queue || [])
            row(table, [j.channel, j.state, j.count]);
        lat.append(node("h2", t("زمن القبول داخل التطبيق", "In-app latency")), node("p", x.types.join(" · ")));
        for (let k of ["mean_ms", "p50_ms", "p95_ms", "p99_ms"]) {
            let line = node("div", "", "line");
            line.append(node("small", k.split("_")[0].toUpperCase()), node("span", m[k] == null ? "—" : m[k].toFixed(1) + " ms"));
            lat.append(line);
        }
        let bar = document.createElement("progress");
        bar.max = m.total || 1;
        bar.value = m.accepted;
        bar.ariaLabel = t("نسبة القبول", "Acceptance");
        lat.append(bar);
        pair.append(jobs, lat);
        let audit = node("article"), log = node("table"), filter = document.createElement("input");
        filter.placeholder = t("بحث في العمليات", "Filter actions");
        filter.ariaLabel = filter.placeholder;
        filter.oninput = () => {
            log.replaceChildren();
            for (let a of x.audit || [])
                if (a.action.includes(filter.value))
                    row(log, [a.action, new Date(a.at).toLocaleString(ar ? "ar" : "en")]);
        };
        filter.dispatchEvent(new Event("input"));
        audit.append(node("h2", t("سجل التدقيق", "Audit log")), filter, log);
        root.append(g, pair, audit);
        const data = await call("inventory");
        const menu = document.createElement("select");
        menu.ariaLabel = t("أقسام الإدارة", "Admin sections");
        const sections = [
            ["نظرة عامة", "Overview", []],
            [
                "التطبيقات",
                "Applications",
                [{ product: x.product, project: data.project, environment: x.environment }],
            ],
            ["المؤسسات", "Organizations", [{ org: x.org }]],
            ["المستخدمون", "Users", data.users],
            ["الأجهزة", "Devices", data.devices],
            [
                "أنواع الأحداث",
                "Event types",
                x.types.map((kind) => ({ kind })),
            ],
            ["الإشعارات", "Notifications", data.events],
            [
                "القوالب",
                "Templates",
                Object.entries(data.templates).map(([id, tr]) => ({
                    id,
                    ...tr,
                })),
            ],
            ["الاشتراكات", "Subscriptions", data.subscriptions],
            ["قنوات التسليم", "Delivery providers", x.queue || []],
            ["سجلات التسليم", "Delivery logs", data.logs],
            ["الإخفاقات", "Failed notifications", data.failed],
            [
                "الطابور",
                "Queue",
                (x.queue || []).filter((j) => ["QUEUED", "PROCESSING", "RETRYING"].includes(j.state)),
            ],
            ["الوصول إلى API", "API access", data.access],
            [
                "الأدوار",
                "Roles",
                [
                    { role: "admin", scope: "overview · inventory · enroll" },
                    { role: "device", scope: "own inbox · preferences" },
                    { role: "sender", scope: "allowed events" },
                ],
            ],
            ["سجل التدقيق", "Audit log", x.audit || []],
            ["التحليلات", "Analytics", [m]],
            ["صحة النظام", "System health", [await call("ready")]],
            [
                "النسخ والاستعادة",
                "Backup and restore",
                [
                    {
                        operator: "./backup.sh /secure/new.dump",
                        restore: "./restore.sh /secure/new.dump restore_review",
                    },
                ],
            ],
            [
                "الإعدادات",
                "Settings",
                [{ environment: x.environment, queue_limit: data.limit }],
            ],
        ];
        sections.push(["تسوية التسليم", "Delivery reconciliation", data.uncertain]);
        sections.forEach(([a, b], i) => menu.add(new Option(t(a, b), String(i))));
        const detail = node("article"), title = node("h2"), grid = node("table");
        const search = document.createElement("input");
        search.placeholder = t("البحث ضمن النتائج", "Search results");
        search.ariaLabel = search.placeholder;
        let matches = [];
        const download = button(t("تصدير النتائج", "Export results"), () => {
            let a = document.createElement("a");
            a.href = URL.createObjectURL(new Blob([JSON.stringify(matches)]));
            a.download = "notify-" + menu.value + ".json";
            a.click();
            URL.revokeObjectURL(a.href);
        });
        function update() {
            let i = Number(menu.value), [a, b, rows] = sections[i];
            detail.hidden = i === 0;
            for (const element of [g, pair, audit])
                element.hidden = i !== 0;
            title.textContent = t(a, b);
            matches = rows.filter((o) => JSON.stringify(o).toLowerCase().includes(search.value.toLowerCase()));
            grid.replaceChildren();
            if (matches.length) {
                const actionable = i === 4 || i === 20;
                row(grid, [...Object.keys(matches[0]), ...(actionable ? [t("إجراء", "Action")] : [])], "th");
                matches.forEach((v) => {
                    row(grid, Object.values(v));
                    if (!actionable)
                        return;
                    const cell = node("td");
                    grid.lastElementChild.append(cell);
                    const add = (label, decision) => {
                        const b = button(label, async () => {
                            if (!confirm(label + " · " + (v.attempt_id || v.device)))
                                return;
                            b.disabled = true;
                            try {
                                if (i === 4)
                                    await call("devices/" + v.device, undefined, "DELETE");
                                else
                                    await call("reconciliation", { attempt_id: v.attempt_id, decision }, "POST");
                                await render();
                                const sel = root.querySelector("select");
                                if (sel) {
                                    sel.value = String(i);
                                    sel.dispatchEvent(new Event("change"));
                                }
                                el("msg").textContent = t("تم الحفظ", "Saved");
                            }
                            catch {
                                b.disabled = false;
                                el("msg").textContent = t("تعذر الحفظ، حدّث القائمة", "Save failed. Refresh the list.");
                            }
                        });
                        cell.append(b);
                    };
                    if (i === 4 && !v.revoked)
                        add(t("إلغاء الجهاز", "Revoke device"), "");
                    if (i === 20 && !v.decision && !v.receipt) {
                        add(t("تأكيد القبول", "Confirm acceptance"), "CONFIRM_ACCEPTED");
                        add(t("تأكيد عدم الإرسال وإعادة المحاولة", "Confirm unsent and retry"), "CONFIRM_NOT_SENT");
                        add(t("إلغاء", "Cancel"), "CANCEL");
                    }
                });
            }
            else
                row(grid, [t("لا توجد نتائج", "No results")]);
        }
        search.oninput = update;
        menu.onchange = () => {
            search.value = "";
            update();
        };
        detail.append(title, node("small", t("نطاق التطبيق الحالي · حتى 100 سجل", "Current application · up to 100 records")), node("br"), search, download, grid);
        root.insertBefore(menu, g);
        root.append(detail);
        update();
    }
    catch {
        root.replaceChildren();
        form.hidden = false;
        call = null;
        el("msg").textContent = t("تحقق من الرمز والاتصال", "Check credential and connection");
    }
    document
        .querySelectorAll("button")
        .forEach((b) => b.classList.add("nx-control-button"));
}
form.onsubmit = (e) => {
    e.preventDefault();
    call = inbox(el("token").value);
    el("token").value = "";
    render();
};
el("lang").onclick = () => {
    ar = !ar;
    render();
};
el("mode").onclick = () => {
    let d = document.documentElement.dataset;
    d.theme = d.theme === "light" ? "dark" : "light";
};
render();
