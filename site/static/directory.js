const directory = document.querySelector("fieldset.browser");
const menu = document.querySelector("#view-menu");
const compact = menu.querySelector("#compact");
const folders = [...directory.querySelectorAll("details")];

function preference(key, fallback) {
    const prefix = "directory-" + key + "=";
    const cookie = document.cookie.split("; ").find(item => item.startsWith(prefix));
    return cookie ? cookie.slice(prefix.length) : fallback;
}

function remember(key, value) {
    document.cookie = `directory-${key}=${value}; Path=/; Max-Age=31536000; SameSite=Lax`;
}

// Sort siblings together. A folder's date is its newest descendant's date.
const names = new Intl.Collator(undefined, { numeric: true, sensitivity: "base" });
function sortDirectory(parent, byDate) {
    const items = [];
    let newest = "";
    for (const child of parent.children) {
        let name, date;
        if (child.matches("details")) {
            name = child.querySelector("summary").textContent;
            date = sortDirectory(child, byDate);
        } else if (child.matches(".entry")) {
            name = child.querySelector("span").textContent;
            date = child.querySelector("time")?.dateTime ?? "";
        } else {
            continue;
        }
        if (date > newest) newest = date;
        items.push({ child, name, date });
    }
    items.sort((a, b) => (byDate && b.date.localeCompare(a.date)) || names.compare(a.name, b.name));
    for (const item of items) parent.append(item.child);
    return newest;
}

function setExpanded(open) {
    for (const folder of folders) folder.open = open;
    remember("expanded", open);
    menu.hidePopover();
}

function restoreView() {
    compact.checked = preference("compact", "false") === "true";
    directory.classList.toggle("compact", compact.checked);
    const byDate = preference("sort", "name") === "date";
    menu.querySelector(byDate ? '[value="date"]' : '[value="name"]').checked = true;
    sortDirectory(directory, byDate);
    const expanded = preference("expanded", "true") === "true";
    for (const folder of folders) folder.open = expanded;
}

compact.addEventListener("change", () => {
    directory.classList.toggle("compact", compact.checked);
    remember("compact", compact.checked);
});
for (const radio of menu.querySelectorAll('[name="sort"]')) {
    radio.addEventListener("change", () => {
        sortDirectory(directory, radio.value === "date");
        remember("sort", radio.value);
    });
}
menu.querySelector("#expand").onclick = () => setExpanded(true);
menu.querySelector("#collapse").onclick = () => setExpanded(false);
restoreView();
document.querySelector("#view").hidden = false;
