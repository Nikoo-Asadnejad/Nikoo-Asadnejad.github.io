"use strict";

const app = document.querySelector("#app");
const page = document.body.dataset.page;
const assets = "../../frontend/public/assets/";
const publicSite = "https://nikoo-asadnejad.github.io";
const pages = {
  articles: ["Articles", "▤", "Write, preview and manage portfolio articles.", "article"],
  projects: ["Projects", "◇", "Manage portfolio projects and their featured technologies.", "project"],
  skills: ["Skills", "✧", "Manage the shared catalog used by projects, the profile and the resume.", "skill"],
  profile: ["Profile", "◎", "Edit the homepage introduction, portrait and contact details."],
  resume: ["Resume", "▥", "Edit the public resume and choose which skills it displays."],
};
const sample = {
  articles: [
    { id: "a1", title: "Building a grounded knowledge assistant", slug: "grounded-knowledge-assistant", description: "Design notes on retrieval, citations and fallback behavior.", status: "Draft", body: "## From search to grounded answers\n\nA useful answer starts with **relevant evidence**. Retrieve the source passages first, then make citations part of the response contract.\n\n## What to verify\n\n- Retrieval coverage\n- Citation accuracy\n- Behavior when evidence is missing", displayOrder: 0 },
    { id: "a2", title: "API key rotation in practice", slug: "api-key-rotation", description: "A checklist for rotating application credentials.", medium: "https://medium.com/", status: "Published", date: "2026-12-10", displayOrder: 1 },
  ],
  projects: [
    { id: "p1", title: "Security Knowledge Assistant", slug: "security-knowledge-assistant", repository: "https://github.com/Nikoo-Asadnejad/Security-Knowledge-Assistant", description: "A retrieval-augmented assistant for finding and citing security guidance.", skills: ["s2", "s3"], featuredSkills: ["s2"], type: "Featured", status: "Published", displayOrder: 0 },
    { id: "p2", title: "Shopping MCP", slug: "shopping-mcp", repository: "https://github.com/Nikoo-Asadnejad/Shopping-MCP", description: "A shopping discovery server for AI clients.", skills: ["s2"], status: "Draft", displayOrder: 1 },
  ],
  skills: [
    { id: "s1", name: "C# / .NET", icon: "dotnet", level: "Advanced" },
    { id: "s2", name: "Python", icon: "python", level: "Intermediate" },
    { id: "s3", name: "PostgreSQL", icon: "postgresql", level: "" },
    { id: "s4", name: "Go", icon: "go", level: "" },
  ],
  profile: { name: "Nikoo Asadnejad", localized: "نیکو اسدنجاد", title: "Senior Software Engineer", summary: "I build backend systems in .NET and develop AI-powered tools with a focus on reliable, maintainable software.", image: assets + "nikoo-asadnejad-portrait.jpeg", alt: "Portrait of Nikoo Asadnejad", email: "hello@example.com", highlights: ["s1", "s2"] },
  resume: {
    summary: "Senior software engineer with experience in C#/.NET, distributed systems and backend architecture.",
    experiences: [{ id: "e1", role: "Senior Software Engineer", company: "Fly Today", description: "Travel technology", start: "2024-01-01", highlights: "Built and maintained backend services.", order: 0 }],
    education: [],
    languages: [{ id: "l1", name: "Persian", proficiency: "Native", order: 0 }, { id: "l2", name: "English", proficiency: "Professional working proficiency", order: 1 }],
    groups: [{ name: "Backend development", ids: ["s1", "s3"] }, { name: "AI engineering", ids: ["s2"] }],
    certificates: [{ id: "c1", title: "Docker & Kubernetes", issuer: "Training provider", kind: "Training", order: 0 }],
  },
};
const storageKey = "nikoo-admin-design-v1";
let data = structuredClone(sample);
try {
  const saved = sessionStorage.getItem(storageKey);
  if (saved) data = JSON.parse(saved);
} catch {
  // File URLs may restrict storage. The current page still works in memory.
}

const escape = (value) => String(value ?? "").replace(/[&<>"']/g, (char) => ({
  "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;",
})[char]);
const checked = (value) => value ? " checked" : "";
const option = (value, label, current) => `<option value="${escape(value)}"${value === current ? " selected" : ""}>${escape(label)}</option>`;
const status = (value) => `<span class="status ${value.toLowerCase()}">${escape(value)}</span>`;
const button = (label, action, style = "") => `<button type="button" class="button ${style}" data-action="${action}">${label}</button>`;
const saveButton = (label) => `<button type="submit" class="button primary">${label}</button>`;
const brand = `<div class="brand"><img src="${assets}nikoo-logo.svg" alt=""><div><strong>Nikoo Asadnejad</strong><small>Portfolio admin</small></div></div>`;
const field = (label, key, value, options = {}) => {
  const { type = "text", required = false, hint = "", wide = false, choices, min, placeholder = "" } = options;
  const attributes = ` name="${key}"${required ? " required" : ""}${hint ? ` aria-describedby="hint-${key}"` : ""}`;
  let input;
  if (choices) {
    input = `<select${attributes}>${choices.map((choice) => Array.isArray(choice) ? option(...choice, value) : option(choice, choice, value)).join("")}</select>`;
  } else if (type === "textarea") {
    input = `<textarea${attributes}>${escape(value)}</textarea>`;
  } else {
    input = `<input${attributes} type="${type}" value="${escape(value)}"${min === undefined ? "" : ` min="${min}"`} placeholder="${escape(placeholder)}">`;
  }
  return `<label class="field${wide ? " wide" : ""}"><span>${label}</span>${input}${hint ? `<small class="hint" id="hint-${key}">${hint}</small>` : ""}</label>`;
};
const lines = { type: "textarea", wide: true };
const url = { type: "url" };
const date = { type: "date" };
const order = { type: "number", min: 0 };
const required = { required: true };
const panel = (title, body, text = "") => `<section class="panel"><div class="panel-head"><h2>${title}</h2>${text ? `<p>${text}</p>` : ""}</div><div class="panel-body stack">${body}</div></section>`;
const titleOf = (item) => item.title || item.name;
const skillOf = (id) => data.skills.find((skill) => skill.id === id);
const uid = () => globalThis.crypto?.randomUUID?.() || String(Date.now());
let selected = data[page]?.[0]?.id ?? "";
let section = "summary";
let message = "";
let query = "";
let filter = "";

function save(messageText) {
  try {
    sessionStorage.setItem(storageKey, JSON.stringify(data));
  } catch {
    // Limit persistence to this page when browser storage is unavailable or full.
    messageText += " Changes are available on this page.";
  }
  message = messageText;
  return messageText;
}

function notice() {
  const target = document.querySelector("#notice");
  target.textContent = message;
  target.hidden = !message;
}

function layout(content) {
  const [title, , description, singular] = pages[page];
  const links = Object.entries(pages).map(([key, [label, icon]]) =>
    `<a href="${key}.html"${key === page ? ' aria-current="page"' : ""}><span class="glyph" aria-hidden="true">${icon}</span>${label}</a>`).join("");
  app.innerHTML = `<a class="skip button primary" href="#main">Skip to content</a>
    <div class="layout"><aside class="sidebar">${brand}<nav class="nav" aria-label="Administration">${links}</nav>
      <footer><a href="login.html"><span class="glyph" aria-hidden="true">↪</span>Sign out</a></footer>
    </aside>
    <main id="main"><div class="topbar"><span>Admin <span aria-hidden="true">/</span> <strong>${title}</strong></span><span class="preview-label">Design preview</span></div>
      <div class="content"><header class="page-head"><div><h1>${title}</h1><p>${description}</p></div>
        ${singular ? button(`+ New ${singular}`, "new", "primary") : ""}
      </header><div id="notice" class="notice" role="status" hidden></div>${content}</div>
    </main></div>`;
  notice();
}

function skillPicker(key, selectedIds = [], catalog = data.skills) {
  if (!catalog.length) return '<p class="hint">No skills available.</p>';
  return `<div class="checks">${catalog.map(({ id, name }) =>
    `<label class="check"><input type="checkbox" name="${key}" value="${escape(id)}"${checked(selectedIds.includes(id))}>${escape(name)}</label>`).join("")}</div>`;
}

function skillTags(ids, fieldName) {
  return ids.map((id) => {
    const name = escape(skillOf(id)?.name || id);
    return `<span class="chip">${name}<input type="hidden" name="${fieldName}" value="${escape(id)}">
      <button type="button" data-remove-skill="${escape(id)}" aria-label="Remove ${name}">×</button></span>`;
  }).join("");
}

function catalogSkillPicker(fieldName, ids = [], label = "") {
  return `<div class="field wide" id="catalog-skill-picker">
    <label for="catalog-skill-search"><strong>${label || "Search skills"}</strong></label>
    <div class="row" id="catalog-skill-tags">${skillTags(ids, fieldName)}</div>
    <div class="skill-combobox">
      <input id="catalog-skill-search" data-skill-field="${fieldName}" role="combobox" aria-autocomplete="list" aria-expanded="false"
        aria-controls="catalog-skill-options" aria-describedby="catalog-skill-hint" autocomplete="off" placeholder="Search skills, e.g. Python">
      <div class="skill-menu" id="catalog-skill-menu" hidden>
        <div id="catalog-skill-options" role="listbox" aria-label="Matching skills"></div>
        <p id="catalog-skill-empty" class="empty" hidden>No matching skills.</p>
      </div>
    </div>
    <small class="hint" id="catalog-skill-hint">Type a name to find an existing skill.</small>
    <span class="sr-only" id="catalog-skill-status" role="status"></span>
  </div>`;
}

function matchingCatalogSkills(query, selectedIds) {
  const search = query.trim().toLowerCase();
  return data.skills.filter(({ id, name }) => !selectedIds.includes(id) && name.toLowerCase().includes(search))
    .sort((left, right) => Number(right.name.toLowerCase().startsWith(search)) - Number(left.name.toLowerCase().startsWith(search))
      || left.name.localeCompare(right.name)).slice(0, 8);
}

function closeSkillMenu(input) {
  document.querySelector("#catalog-skill-menu").hidden = true;
  input.setAttribute("aria-expanded", "false");
  input.removeAttribute("aria-activedescendant");
}

function showSkillMatches(input) {
  const options = document.querySelector("#catalog-skill-options");
  const selectedIds = new FormData(input.form).getAll(input.dataset.skillField);
  const matches = matchingCatalogSkills(input.value, selectedIds);
  options.innerHTML = matches.map(({ id, name }, index) =>
    `<button id="catalog-skill-option-${index}" type="button" role="option" aria-selected="false"
      tabindex="-1" data-choose-skill="${escape(id)}">${escape(name)}</button>`).join("");
  document.querySelector("#catalog-skill-empty").hidden = matches.length > 0;
  document.querySelector("#catalog-skill-menu").hidden = false;
  input.setAttribute("aria-expanded", "true");
  input.removeAttribute("aria-activedescendant");
}

function changeCatalogSkills(id, adding) {
  const input = document.querySelector("#catalog-skill-search");
  const formData = new FormData(input.form);
  const fieldName = input.dataset.skillField;
  const existing = formData.getAll(fieldName);
  const skill = skillOf(id);
  if (adding && (!skill || existing.includes(id))) return;
  const ids = adding ? [...existing, id] : existing.filter((value) => value !== id);
  document.querySelector("#catalog-skill-tags").innerHTML = skillTags(ids, fieldName);
  const featuredPicker = document.querySelector("#featured-picker");
  if (featuredPicker) {
    featuredPicker.innerHTML = skillPicker("featuredSkills", formData.getAll("featuredSkills"),
      data.skills.filter((item) => ids.includes(item.id)));
  }
  document.querySelector("#catalog-skill-status").textContent = `${skill?.name || "Skill"} ${adding ? "added" : "removed"}.`;
  input.value = "";
  input.focus();
  closeSkillMenu(input);
}

function editor(body) {
  return `<div class="field wide"><span id="body-label">Article body</span><div class="editor">
    <div class="editor-bar row between"><div class="row">
      <button class="tab" type="button" aria-pressed="true" data-action="write">Write</button>
      <button class="tab" type="button" aria-pressed="false" data-action="preview">Preview</button>
    </div><div class="row" id="editor-tools">
      <button class="tool" type="button" data-format="heading">Heading</button>
      <button class="tool" type="button" data-format="bold"><strong>Bold</strong></button>
      <button class="tool" type="button" data-format="list">List</button>
      <button class="tool" type="button" data-format="code">Code</button>
      <button class="tool" type="button" data-format="link">Link</button>
    </div></div>
    <textarea id="markdown" name="body" aria-labelledby="body-label" spellcheck="true">${escape(body)}</textarea>
    <div id="markdown-preview" class="markdown" hidden></div>
    </div><span class="hint">Markdown · Leave blank for a link-only article.</span></div>`;
}

function publishing(item) {
  return `<details class="wide"><summary>Publishing and placement</summary><div class="fields">
    ${field("Placement", "type", item.type || "Normal", { choices: ["Normal", "Featured"] })}
    ${field("Display order", "displayOrder", item.displayOrder ?? 0, order)}
    ${field("Featured order", "featuredOrder", item.featuredOrder, order)}
  </div></details>`;
}

function validArticleSlug(slug) {
  return slug.length <= 160 && /^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(slug) && !["featured", "order"].includes(slug);
}

function articleSearchPreview(article) {
  const slug = article.slug?.trim() || "";
  const hasBody = Boolean(article.body?.trim());
  if (!hasBody && article.medium?.trim()) {
    return '<p>External article · The portfolio listing links to Medium.</p>';
  }
  const title = article.seoTitle?.trim() || article.title?.trim() || "Article title";
  const description = article.seoDescription?.trim() || article.description?.trim() || "Add an excerpt to describe the article.";
  const validSlug = validArticleSlug(slug);
  const articleUrl = `${publicSite}/articles/${validSlug ? slug : "{slug}"}/`;
  const ready = hasBody && validSlug && article.date && article.title?.trim() && article.description?.trim();
  return `<div class="search-result">
    <span class="hint search-url">${escape(articleUrl)}</span>
    <strong>${escape(title)} | Nikoo Asadnejad</strong>
    <p>${escape(description)}</p>
    </div><p class="hint">${ready
      ? "Core publishing fields complete. Public crawlability is checked after deployment."
      : "For an on-site article, add a title, slug, excerpt, publication date and Markdown body."}</p>`;
}

function articleDiscoveryFields(item) {
  return `<section class="wide discovery" aria-labelledby="discovery-heading">
    <div><h3 id="discovery-heading">Search &amp; discovery</h3>
      <p class="hint">Preview the metadata for the public article. Search engines may display different text.</p>
    </div>
    <div class="fields">
      ${field("SEO title", "seoTitle", item.seoTitle, { hint: "Defaults to the article title." })}
      ${field("Content language", "language", item.language || "en", { hint: "Use a language tag such as en or fa." })}
      ${field("SEO description", "seoDescription", item.seoDescription, { ...lines, hint: "Defaults to the excerpt." })}
      ${field("Topics", "tags", item.tags, { hint: "Separate topics with commas." })}
      <div class="field"><span>Author</span><p>${escape(data.profile.name)}</p></div>
      ${field("Cover image URL", "cover", item.cover, url)}
      ${field("Image alt text", "coverAlt", item.coverAlt, { hint: "Describe the image when a cover is provided." })}
    </div>
    <div class="search-preview" id="article-search-preview">${articleSearchPreview(item)}</div>
  </section>`;
}

function collectionFields(item) {
  if (page === "skills") {
    return field("Skill name", "name", item.name, required)
      + field("Icon key", "icon", item.icon, { hint: "Optional key from the site's icon catalog." })
      + field("Level", "level", item.level || "", { choices: [["", "Unspecified"], "Foundational", "Intermediate", "Advanced", "Expert"] });
  }

  const identity = field("Title", "title", item.title, { ...required, wide: true })
    + field("Slug", "slug", item.slug, required)
    + (page === "projects" ? field("Repository URL", "repository", item.repository, { ...url, ...required })
      : field("Publication date", "date", item.date, date))
    + field(page === "articles" ? "Excerpt" : "Description", "description", item.description, { ...lines, ...required });

  if (page === "projects") {
    return identity + catalogSkillPicker("skills", item.skills, "Technologies") + `
      <div class="wide"><h3>Featured technologies</h3><span class="hint">Choose from the technologies attached above.</span>
        <div id="featured-picker">${skillPicker("featuredSkills", item.featuredSkills, data.skills.filter(({ id }) => item.skills?.includes(id)))}</div>
      </div>${publishing(item)}`;
  }

  return identity + editor(item.body) + field("Medium URL", "medium", item.medium, {
    ...url, wide: true, hint: "Leave the Markdown body empty for a link-only entry.",
  }) + articleDiscoveryFields(item) + publishing(item);
}

function results() {
  const filtered = data[page].filter((item) => titleOf(item).toLowerCase().includes(query.toLowerCase()) && (!filter || item.status === filter));
  return filtered.map((item) => `<button type="button" class="record" data-select="${escape(item.id)}" aria-pressed="${item.id === selected}">
    <span class="row between"><strong>${escape(titleOf(item))}</strong>${item.status ? status(item.status) : ""}</span>
    <small>${escape(item.slug || item.level || "Level unspecified")}</small>
  </button>`).join("") || '<p class="empty">No matching records.</p>';
}

function collection() {
  const [title, , , singular] = pages[page];
  const item = data[page].find(({ id }) => id === selected) || {};
  const lifecycle = page === "skills" ? "" : `
    ${item.id && item.status !== "Archived" ? button("Archive", "archive", "secondary") : ""}
    ${item.status === "Published" ? button("Unpublish", "unpublish", "secondary") : button("Publish", "publish", "secondary")}`;
  layout(`<div class="grid"><section class="panel"><div class="panel-head"><h2>All ${title.toLowerCase()}</h2></div>
    <div class="filter"><input type="search" id="search" aria-label="Search ${title.toLowerCase()}" placeholder="Search ${title.toLowerCase()}" value="${escape(query)}">
    ${page === "skills" ? "" : `<select id="filter" aria-label="Filter by status">${option("", "All statuses", filter)}${["Draft", "Published", "Archived"].map((value) => option(value, value, filter)).join("")}</select>`}
    </div><div class="list" id="results">${results()}</div></section>
    <form class="panel" id="collection-form"><div class="panel-head row between"><h2>${item.id ? "Edit" : "New"} ${singular}</h2>
      ${page !== "skills" ? status(item.status || "Draft") : ""}</div>
      <div class="panel-body fields">${collectionFields(item)}</div>
      <div class="panel-foot actions">${saveButton(page !== "skills" && (!item.status || item.status === "Draft") ? "Save draft" : "Save changes")}${lifecycle}</div>
    </form></div>`);
}

function profile() {
  const item = data.profile;
  const validImage = item.image?.startsWith(assets) || /^https?:\/\//i.test(item.image || "");
  layout(`<form id="profile-form" class="stack"><div class="grid profile-grid">
    <div class="stack">
      ${panel("Identity", `<div class="fields">${field("Display name", "name", item.name, required)}${field("Localized name", "localized", item.localized)}
        ${field("Professional title", "title", item.title, { ...required, wide: true })}${field("Homepage summary", "summary", item.summary, { ...lines, ...required })}</div>`)}
      ${panel("Contact", `<div class="fields">${field("Public email", "email", item.email, { type: "email" })}${field("Public phone", "phone", item.phone, { type: "tel" })}
        ${field("Location", "location", item.location, { wide: true })}</div>`, "Use contact details you want to show on the public site.")}
    </div><div class="stack">
      ${panel("Profile image", `<div class="row photo-row">${validImage ? `<img class="portrait" src="${escape(item.image)}" alt="${escape(item.alt)}">` : ""}
        <label class="field"><span>Choose an image to preview</span><input type="file" id="portrait-file" accept="image/*"></label></div>
        <img class="portrait" id="upload-preview" alt="Selected image preview" hidden>
        ${field("Image path or URL", "image", item.image, required)}${field("Image alt text", "alt", item.alt, required)}`)}
      ${panel("Homepage skills", catalogSkillPicker("highlights", item.highlights), "Choose skills for the homepage technology ribbons.")}
    </div></div><div class="actions">${saveButton("Save profile")}</div></form>`);
}

const sections = {
  summary: "Summary", experiences: "Experience", education: "Education",
  languages: "Languages", groups: "Skills", certificates: "Courses & certificates",
};
const childLabels = { experiences: "experience", education: "education entry", languages: "language", certificates: "course or certificate" };
const childFields = {
  experiences: [
    ["Job title", "role", required], ["Company", "company", required],
    ["Start date", "start", { ...date, ...required }], ["End date", "end", { ...date, hint: "Leave blank for a current role." }],
    ["Company URL", "companyUrl", url], ["Company logo URL", "logoUrl", url],
    ["Company description", "description", lines], ["Achievements", "highlights", { ...lines, hint: "Enter one achievement per line." }],
  ],
  education: [
    ["Institution", "institution", { ...required, wide: true }], ["Field of study", "subject", required],
    ["Degree level", "degree", { choices: ["Bachelor", "Master", "Doctorate", "Other"] }],
    ["Start date", "start", { ...date, ...required }], ["End date", "end", date],
  ],
  languages: [["Language", "name", required], ["Proficiency", "proficiency", required]],
  certificates: [
    ["Title", "title", { ...required, wide: true }], ["Issuer or provider", "issuer", required],
    ["Type", "kind", { choices: [["", "Unspecified"], "Training", "Certification", "Attendance"] }],
    ["Issued on", "issued", date], ["Duration (hours)", "duration", { type: "number", min: 1 }],
    ["Credential URL", "credentialUrl", url], ["Certificate image URL", "imageUrl", url],
    ["Certificate document URL", "documentUrl", { ...url, wide: true }], ["Topics", "topics", lines],
  ],
};

function childTitle(item) {
  return item.role || item.institution || item.name || item.title;
}

function resumeContent() {
  const values = data.resume[section];
  if (section === "summary") {
    return `<form id="summary-form" class="stack">${field("Resume summary", "summary", values, { ...lines, ...required, hint: "Use a blank line between paragraphs." })}
      <div class="actions">${saveButton("Save summary")}</div></form>`;
  }
  if (section === "groups") {
    return `<div class="stack">${values.map((group, index) => {
      const attached = group.ids.map((id) => `<span class="chip">${escape(skillOf(id)?.name || id)}
        <button type="button" aria-label="Detach ${escape(skillOf(id)?.name || id)}" data-detach="${escape(id)}" data-group="${index}">×</button></span>`).join("");
      const choices = data.skills.filter(({ id }) => !group.ids.includes(id));
      return `<section><h3>${escape(group.name)}</h3><div class="item row">${attached || '<p>No skills attached.</p>'}</div>
        <form class="item row" data-attach="${index}">
          <label class="field"><span>Catalog skill</span><select name="skill" required>
            ${option("", choices.length ? "Choose a skill" : "All skills attached", "")}
            ${choices.map((skill) => option(skill.id, skill.name, "")).join("")}
          </select></label><button style="align-self:end" class="button secondary" type="submit"${choices.length ? "" : " disabled"}>Attach skill</button>
        </form></section>`;
    }).join("")}</div>`;
  }
  return `<div class="row"><button type="button" class="button primary small" data-child="">+ Add ${childLabels[section]}</button></div>
    <div>${values.map((item) => `<div class="item row between">
      <div><h3>${escape(childTitle(item))}</h3><small class="muted">${escape(item.company || item.subject || item.proficiency || item.issuer)}</small></div>
      <div class="actions"><button type="button" class="button small secondary" data-child="${escape(item.id)}" aria-label="Edit ${escape(childTitle(item))}">Edit</button>
        ${section === "languages" ? `<button type="button" class="button small secondary danger" data-remove="${escape(item.id)}" aria-label="Remove ${escape(childTitle(item))}">Remove</button>` : ""}</div>
      </div>`).join("") || `<p>No ${sections[section].toLowerCase()} entries yet.</p>`}</div>`;
}

function resume(focusSelector) {
  layout(`<div class="grid resume-grid"><nav class="panel list" aria-label="Resume sections">${Object.entries(sections).map(([key, label]) =>
    `<button type="button" class="section-link" data-section="${key}" aria-pressed="${key === section}">${label}</button>`).join("")}
    </nav>${panel(sections[section], resumeContent(), section === "groups" ? "Attach or detach skills from the shared catalog." : "")}
    </div><dialog class="panel" id="child-dialog" aria-labelledby="dialog-title"></dialog>`);
  if (focusSelector) app.querySelector(focusSelector)?.focus();
}

function openChild(id, removing = false) {
  const dialog = document.querySelector("#child-dialog");
  const item = data.resume[section].find((record) => record.id === id) || {};
  const headline = removing ? "Remove language" : `${item.id ? "Edit" : "Add"} ${childLabels[section]}`;
  const content = removing
    ? `<p class="wide">Remove ${escape(childTitle(item))} from the resume?</p>`
    : childFields[section].map(([label, key, options]) => field(label, key, item[key], options)).join("")
      + field("Display order", "order", item.order ?? data.resume[section].length, order);
  dialog.innerHTML = `<form id="child-form" data-id="${escape(id)}" data-remove-item="${removing}">
    <div class="panel-head"><h2 id="dialog-title">${headline}</h2></div>
    <div class="panel-body fields">${content}</div>
    <div class="panel-foot actions">${saveButton(removing ? "Remove language" : "Save entry")}${button("Cancel", "close-dialog", "secondary")}</div>
  </form>`;
  dialog.showModal();
  if (removing) dialog.querySelector("[data-action=close-dialog]").focus();
}

function login() {
  app.innerHTML = `<main class="login"><div class="panel login-card stack">${brand}
    <div class="intro"><h1>Sign in</h1><p>Manage your portfolio content.</p></div>
    <form class="stack" id="login-form">
      <label class="field"><span>Username</span><input name="username" autocomplete="username" placeholder="Username" required></label>
      <div class="field"><label for="password"><strong>Password</strong></label><div class="password">
        <input id="password" name="password" type="password" autocomplete="current-password" required>
        <button type="button" class="button secondary small" data-action="password" aria-label="Show password" aria-controls="password">Show</button>
      </div></div>
      ${saveButton("Sign in")}
    </form>
    <p class="hint">Design preview. Use sample values or open the workspace directly.</p>
    <a class="button secondary" href="articles.html">Open sample workspace <span aria-hidden="true">→</span></a>
  </div></main>`;
}

function render() {
  if (page === "login") login();
  else if (page === "resume") resume();
  else if (page === "profile") profile();
  else collection();
}

function inlineMarkdown(value) {
  return value.split(/(\*\*[^*\n]+\*\*|\x60[^\x60\n]+\x60|\[[^\]\n]+\]\(https?:\/\/[^)\s]+\))/g).map((part) => {
    if (part.startsWith("**") && part.endsWith("**") && part.length > 4) return `<strong>${escape(part.slice(2, -2))}</strong>`;
    if (part.charCodeAt(0) === 96 && part.charCodeAt(part.length - 1) === 96 && part.length > 2) return `<code>${escape(part.slice(1, -1))}</code>`;
    const link = part.match(/^\[([^\]]+)\]\((https?:\/\/[^)\s]+)\)$/);
    if (link) return `<a href="${escape(link[2])}" target="_blank" rel="noopener noreferrer">${escape(link[1])}</a>`;
    return escape(part);
  }).join("");
}

function markdownPreview(value) {
  if (!value.trim()) return "<p>Start writing to see a preview.</p>";
  return value.trim().split(/\n\s*\n/).map((block) => {
    const heading = block.match(/^#{1,6}\s+([^\n]+)$/);
    if (heading) return `<h3>${inlineMarkdown(heading[1])}</h3>`;
    if (block.startsWith("\x60\x60\x60") && block.endsWith("\x60\x60\x60")) {
      return `<pre><code>${escape(block.split("\n").slice(1, -1).join("\n"))}</code></pre>`;
    }
    const rows = block.split("\n");
    if (rows.every((row) => row.startsWith("- "))) return `<ul>${rows.map((row) => `<li>${inlineMarkdown(row.slice(2))}</li>`).join("")}</ul>`;
    return `<p>${inlineMarkdown(block)}</p>`;
  }).join("");
}

function formatMarkdown(format) {
  const editor = document.querySelector("#markdown");
  const [before, after, placeholder] = {
    heading: ["## ", "", "Heading"], bold: ["**", "**", "bold text"], list: ["- ", "", "List item"],
    code: ["\x60", "\x60", "code"], link: ["[", "](https://example.com)", "link text"],
  }[format];
  const start = editor.selectionStart;
  const end = editor.selectionEnd;
  const text = editor.value.slice(start, end) || placeholder;
  editor.setRangeText(before + text + after, start, end, "select");
  editor.focus();
  editor.setSelectionRange(start + before.length, start + before.length + text.length);
}

function formValues(form) {
  return Object.fromEntries(new FormData(form));
}

function saveCollection(form, action) {
  const previous = data[page].find(({ id }) => id === selected);
  const fields = formValues(form);
  if (page === "articles") fields.slug = fields.slug.trim();
  if (page === "articles" && action === "publish" && (!fields.date || (!fields.body.trim() && !fields.medium))) {
    message = "To publish, add a publication date and either article text or a Medium URL.";
    notice();
    form.elements.date.focus();
    return;
  }
  if (page === "articles" && action === "publish" && !validArticleSlug(fields.slug)) {
    message = "Choose a slug of up to 160 characters using lowercase letters, numbers and single hyphens. The slugs “featured” and “order” are reserved.";
    notice();
    form.elements.slug.focus();
    return;
  }
  const record = { ...fields, id: selected || uid() };
  if (page !== "skills") {
    record.status = { publish: "Published", unpublish: "Draft", archive: "Archived" }[action] || previous?.status || "Draft";
  }
  if (page === "projects") {
    const formData = new FormData(form);
    record.skills = formData.getAll("skills");
    record.featuredSkills = formData.getAll("featuredSkills");
  }
  if (previous) data[page][data[page].indexOf(previous)] = record;
  else data[page].unshift(record);
  selected = record.id;
  query = filter = "";
  save(action ? `${pages[page][3]} marked ${record.status.toLowerCase()} in this preview.` : "Changes saved in this preview.");
  collection();
  document.querySelector("#collection-form h2").setAttribute("tabindex", "-1");
  document.querySelector("#collection-form h2").focus();
}

app.addEventListener("input", (event) => {
  if (event.target.id === "catalog-skill-search") {
    if (event.target.value.trim()) showSkillMatches(event.target);
    else closeSkillMenu(event.target);
    return;
  }
  if (page === "articles" && event.target.form?.id === "collection-form") {
    document.querySelector("#article-search-preview").innerHTML = articleSearchPreview(formValues(event.target.form));
    return;
  }
  if (event.target.id !== "search") return;
  query = event.target.value;
  document.querySelector("#results").innerHTML = results();
});

app.addEventListener("keydown", (event) => {
  const input = event.target;
  if (input.id !== "catalog-skill-search" || event.isComposing) return;
  if (event.key === "Escape") {
    closeSkillMenu(input);
    return;
  }
  const active = input.getAttribute("aria-activedescendant");
  if (event.key === "Enter") {
    event.preventDefault();
    const option = active && document.getElementById(active);
    if (option) changeCatalogSkills(option.dataset.chooseSkill, true);
    return;
  }
  if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
  event.preventDefault();
  if (input.getAttribute("aria-expanded") === "false") showSkillMatches(input);
  const options = [...document.querySelectorAll("#catalog-skill-options [role=option]")];
  if (!options.length) return;
  const current = options.findIndex((option) => option.id === active);
  const next = event.key === "ArrowDown" ? Math.min(current + 1, options.length - 1)
    : current < 0 ? options.length - 1 : Math.max(current - 1, 0);
  options.forEach((option, index) => option.setAttribute("aria-selected", String(index === next)));
  input.setAttribute("aria-activedescendant", options[next].id);
  options[next].scrollIntoView({ block: "nearest" });
});

app.addEventListener("mousedown", (event) => {
  if (event.target.closest("[data-choose-skill]")) event.preventDefault();
});

app.addEventListener("focusout", (event) => {
  if (event.target.id === "catalog-skill-search" && !event.relatedTarget?.closest("#catalog-skill-menu")) {
    closeSkillMenu(event.target);
  }
});

let uploadPreview;
app.addEventListener("change", (event) => {
  const target = event.target;
  if (target.id === "filter") {
    filter = target.value;
    document.querySelector("#results").innerHTML = results();
  } else if (target.id === "portrait-file") {
    if (uploadPreview) URL.revokeObjectURL(uploadPreview);
    const preview = document.querySelector("#upload-preview");
    const file = target.files[0];
    preview.hidden = !file;
    if (file) {
      uploadPreview = URL.createObjectURL(file);
      preview.src = uploadPreview;
      message = "File selected for preview. Save profile uses the image path field.";
      notice();
    }
  }
});

app.addEventListener("click", (event) => {
  const target = event.target.closest("button");
  if (!target || target.type === "submit") return;
  if (target.dataset.chooseSkill || target.dataset.removeSkill) {
    changeCatalogSkills(target.dataset.chooseSkill || target.dataset.removeSkill, Boolean(target.dataset.chooseSkill));
    return;
  }
  const { action, select, format, section: sectionKey, child, remove, detach, group } = target.dataset;
  if (select || action === "new") {
    selected = select || "";
    message = "";
    collection();
    document.querySelector("#collection-form input").focus();
  } else if (action === "write" || action === "preview") {
    const showingPreview = action === "preview";
    const editor = document.querySelector("#markdown");
    const preview = document.querySelector("#markdown-preview");
    if (showingPreview) preview.innerHTML = markdownPreview(editor.value);
    preview.hidden = !showingPreview;
    editor.hidden = showingPreview;
    document.querySelector("#editor-tools").hidden = showingPreview;
    document.querySelector("[data-action=write]").setAttribute("aria-pressed", String(!showingPreview));
    document.querySelector("[data-action=preview]").setAttribute("aria-pressed", String(showingPreview));
  } else if (format) {
    formatMarkdown(format);
  } else if (["publish", "archive", "unpublish"].includes(action)) {
    const form = target.form;
    if (form.reportValidity()) saveCollection(form, action);
  } else if (sectionKey) {
    section = sectionKey;
    message = "";
    resume(`[data-section="${section}"]`);
  } else if (child !== undefined || remove) {
    openChild(remove || child, Boolean(remove));
  } else if (detach) {
    const selection = data.resume.groups[group];
    selection.ids = selection.ids.filter((id) => id !== detach);
    save("Skill detached from the resume in this preview.");
    resume(`[data-attach="${group}"] select`);
  } else if (action === "close-dialog") {
    document.querySelector("#child-dialog").close();
  } else if (action === "password") {
    const password = document.querySelector("#password");
    const show = password.type === "password";
    password.type = show ? "text" : "password";
    target.textContent = show ? "Hide" : "Show";
    target.setAttribute("aria-label", show ? "Hide password" : "Show password");
  }
});

app.addEventListener("submit", (event) => {
  event.preventDefault();
  const form = event.target;
  if (form.id === "login-form") {
    location.href = "articles.html";
  } else if (form.id === "collection-form") {
    saveCollection(form);
  } else if (form.id === "profile-form") {
    data.profile = { ...formValues(form), highlights: new FormData(form).getAll("highlights") };
    save("Profile changes saved in this preview.");
    notice();
  } else if (form.id === "summary-form") {
    data.resume.summary = formValues(form).summary;
    save("Resume summary saved in this preview.");
    notice();
  } else if (form.dataset.attach !== undefined) {
    const group = form.dataset.attach;
    data.resume.groups[group].ids.push(formValues(form).skill);
    save("Skill attached to the resume in this preview.");
    resume(`[data-attach="${group}"] select`);
  } else if (form.id === "child-form") {
    const previous = data.resume[section];
    const { id, removeItem } = form.dataset;
    const fields = formValues(form);
    if (fields.start && fields.end && fields.end < fields.start) {
      form.elements.end.setCustomValidity("End date must be on or after the start date.");
      form.elements.end.reportValidity();
      form.elements.end.addEventListener("input", () => form.elements.end.setCustomValidity(""), { once: true });
      return;
    }
    if (removeItem === "true") data.resume[section] = previous.filter((item) => item.id !== id);
    else if (id) data.resume[section] = previous.map((item) => item.id === id ? { ...fields, id } : item);
    else previous.push({ ...fields, id: uid() });
    document.querySelector("#child-dialog").close();
    save(removeItem === "true" ? "Language removed in this preview." : "Resume entry saved in this preview.");
    resume(`[data-child="${id}"]`);
  }
});

render();
