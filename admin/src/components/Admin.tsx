"use client";
import { FormEvent, useCallback, useEffect, useState } from "react";
import { usePathname, useRouter } from "next/navigation";
import { ApiError, restoreSession, request } from "../lib/api";
import {
  defaults,
  fields,
  read,
  RecordData,
  Value,
  write,
} from "../lib/fields";
import ContentTable from "./ContentTable";
import SkillPicker from "./SkillPicker";
import Editor from "./Editor";
import type { Me, References } from "../lib/contracts";
import PortraitUpload from "./PortraitUpload";
import { publicSite } from "../lib/publicSite";
import PublishingStatus from "./PublishingStatus";
import ContactForm from "./ContactForm";
import SkillName from "./SkillName";
type Result = {
  items: RecordData[];
  total: number;
  resumeVersion?: number;
};
const labels: Record<string, string> = {
  articles: "Articles",
  projects: "Projects",
  skills: "Skills",
  profile: "Profile",
  resume: "Resume",
  summary: "Summary",
  experiences: "Experience",
  education: "Education",
  languages: "Languages",
  courses: "Courses & certificates",
};
const name = (x: RecordData) =>
  String(x.title || x.name || x.jobTitle || x.institutionName || "Untitled");
export default function Admin() {
  const pathname = usePathname();
  return <Workspace key={pathname} />;
}
function Workspace() {
  const router = useRouter(),
    path = usePathname().split("/").filter(Boolean);
  const resource = path[1] || "articles",
    section = resource === "resume" ? path[2] || "summary" : "";
  const recordId = resource !== "resume" ? path[2] : undefined;
  const fullPageCollection = resource === "articles" || resource === "projects";
  const collectionEditor = fullPageCollection && Boolean(recordId);
  const kind =
    resource === "resume"
      ? section === "summary"
        ? "resume"
        : section
      : resource;
  const child =
    resource === "resume" && !["summary", "skills"].includes(section);
  const singleton = resource === "profile" || kind === "resume";
  const endpoint = child ? "/resume/" + section : "/" + resource;
  const [me, setMe] = useState<Me>(),
    [ready, setReady] = useState(resource === "login"),
    [busy, setBusy] = useState(false),
    [loading, setLoading] = useState(true);
  const [error, setError] = useState(""),
    [message, setMessage] = useState(""),
    [items, setItems] = useState<RecordData[]>([]),
    [draft, setDraft] = useState<RecordData>({});
  const [version, setVersion] = useState<number>(),
    [refs, setRefs] = useState<References>(),
    [search, setSearch] = useState(""),
    [page, setPage] = useState(1),
    [total, setTotal] = useState(0),
    [dirty, setDirty] = useState(false);
  const [contactDirty, setContactDirty] = useState(false);
  const [portraitPending, setPortraitPending] = useState(false);
  const hasUnsavedChanges = dirty || contactDirty || portraitPending;
  const [statusFilter, setStatusFilter] = useState("");
  const visibleItems = items.filter(
    (item) => !statusFilter || item.status === statusFilter,
  );
  const can = (permission: string) => !!me?.permissions.includes(permission);
  const writable = can(resource + (draft.id || child ? ".update" : ".create"));
  async function run(work: () => Promise<void>) {
    if (busy) return;
    setBusy(true);
    setError("");
    setMessage("");
    try {
      await work();
    } catch (e) {
      setError(e instanceof Error ? e.message : "Request failed.");
      if (e instanceof ApiError && e.status === 401)
        router.replace("/admin/login");
    } finally {
      setBusy(false);
    }
  }
  function navigate(url: string) {
    if (!hasUnsavedChanges || confirm("Discard unsaved changes?")) {
      setDirty(false);
      router.push(url);
    }
  }
  useEffect(() => {
    const unload = (e: BeforeUnloadEvent) => {
      if (hasUnsavedChanges) {
        e.preventDefault();
        e.returnValue = "";
      }
    };
    window.addEventListener("beforeunload", unload);
    return () => window.removeEventListener("beforeunload", unload);
  }, [hasUnsavedChanges]);
  useEffect(() => {
    if (resource === "login") return;
    let alive = true;
    restoreSession()
      .then(() => request<Me>("/auth/me"))
      .then((result) => {
        if (alive) {
          setMe(result);
          setReady(true);
        }
      })
      .catch((error) => {
        if (!alive) return;
        if (error instanceof ApiError && error.status === 401)
          router.replace("/admin/login");
        else {
          setError(error.message);
          setReady(true);
        }
      });
    return () => {
      alive = false;
    };
  }, [resource, router]);
  const fetchView = useCallback(async () => {
    if (resource === "resume" && section === "skills") {
      const references = await request<References>("/resume/references");
      return {
        references,
        draft: undefined,
        version: references.resumeVersion,
        items: undefined,
        total: undefined,
      };
    }
    if (singleton) {
      try {
        const draft = await request<RecordData>(endpoint);
        return {
          draft,
          version: draft.version,
          references: undefined,
          items: undefined,
          total: undefined,
        };
      } catch (error) {
        if (!(error instanceof ApiError) || error.status !== 404) throw error;
        return {
          draft: defaults(kind),
          version: undefined,
          references: undefined,
          items: undefined,
          total: undefined,
        };
      }
    }
    if (fullPageCollection && recordId) {
      const draft =
        recordId === "new"
          ? defaults(kind)
          : await request<RecordData>(endpoint + "/" + recordId);
      return {
        draft,
        version: draft.version,
        references: undefined,
        items: undefined,
        total: undefined,
      };
    }
    const list = await request<Result>(
      endpoint +
        "?page=" +
        page +
        "&limit=20&search=" +
        encodeURIComponent(search),
    );
    const draft =
      recordId && recordId !== "new"
        ? await request<RecordData>(endpoint + "/" + recordId)
        : defaults(kind);
    return {
      draft,
      version: child ? list.resumeVersion : draft.version,
      references: undefined,
      items: list.items || [],
      total: list.total || 0,
    };
  }, [
    resource,
    section,
    singleton,
    endpoint,
    kind,
    page,
    search,
    recordId,
    fullPageCollection,
    child,
  ]);
  const applyView = useCallback(
    (view: Awaited<ReturnType<typeof fetchView>>) => {
      if (view.references) setRefs(view.references);
      if (view.draft) setDraft(view.draft);
      if (view.items) setItems(view.items);
      if (view.total !== undefined) setTotal(view.total);
      setVersion(view.version);
      setDirty(false);
      setError("");
      setLoading(false);
    },
    [],
  );
  const load = useCallback(async () => {
    try {
      applyView(await fetchView());
    } catch (error) {
      setError(
        error instanceof Error ? error.message : "Unable to load records.",
      );
      setLoading(false);
    }
  }, [fetchView, applyView]);
  useEffect(() => {
    if (
      !ready ||
      !me ||
      me.user.mustChangePassword ||
      !me.permissions.includes(resource + ".read")
    )
      return;
    let alive = true;
    fetchView()
      .then((view) => {
        if (alive) applyView(view);
      })
      .catch((error) => {
        if (alive) {
          setError(error.message);
          setLoading(false);
        }
      });
    return () => {
      alive = false;
    };
  }, [ready, me, resource, fetchView, applyView]);
  function edit(key: string, value: Value) {
    setDraft((old) => write(old, key, value));
    setDirty(true);
  }
  async function select(item: RecordData) {
    if (dirty && !confirm("Discard unsaved changes?")) return;
    await run(async () => {
      const result = await request<
        RecordData & {
          item?: RecordData;
          resumeVersion?: number;
        }
      >(endpoint + "/" + item.id);
      setDraft(result.item || result);
      setVersion(result.resumeVersion || result.version);
      setDirty(false);
    });
  }
  async function save(e: FormEvent) {
    e.preventDefault();
    const startDate = String(draft.startDate || "");
    const endDate = String(draft.endDate || "");
    const datePrecision = Math.min(startDate.length, endDate.length);
    if (
      startDate &&
      endDate &&
      endDate.slice(0, datePrecision) < startDate.slice(0, datePrecision)
    ) {
      setError("End date must be on or after the start date.");
      return;
    }
    await run(async () => {
      let payload: RecordData = {};
      if (
        draft.image &&
        typeof draft.image === "object" &&
        !Array.isArray(draft.image)
      )
        payload.image = { ...draft.image };
      for (const field of fields[kind] || [])
        payload = write(
          payload,
          field.key,
          read(draft, field.key) ??
            (field.type?.startsWith("nullable") ? null : ""),
        );
      for (const field of fields[kind] || []) {
        const value = read(payload, field.key);
        if (Array.isArray(value))
          payload = write(
            payload,
            field.key,
            value.map((item) => item.trim()).filter(Boolean),
          );
      }
      for (const key of [
        "skillIds",
        "featuredSkillIds",
        "highlightSkillIds",
        "linkIds",
      ])
        if (draft[key] !== undefined) payload[key] = draft[key];
      if (kind === "resume") {
        payload.cvDocumentUrl = draft.cvDocumentUrl || "";
        payload.cvPreviewUrl = draft.cvPreviewUrl || "";
      }
      if (kind === "skills" && !payload.level) payload.level = null;
      if (["articles", "projects"].includes(kind))
        payload.status = draft.status || "Draft";
      const result = await request<
        RecordData & {
          item?: RecordData;
          resumeVersion?: number;
        }
      >(
        singleton || !draft.id ? endpoint : endpoint + "/" + draft.id,
        draft.id ? "PATCH" : "POST",
        payload,
        child ? version : draft.version,
      );
      setDraft(result.item || result);
      setVersion(result.resumeVersion || result.version);
      setDirty(false);
      if (!singleton && !child && !draft.id)
        router.replace("/admin/" + resource + "/" + result.id);
      setMessage("Saved in Go.");
      if (!singleton && !fullPageCollection) {
        const list = await request<Result>(
          endpoint +
            "?page=" +
            page +
            "&limit=20&search=" +
            encodeURIComponent(search),
        );
        setItems(list.items || []);
        setTotal(list.total || 0);
      }
    });
  }
  function controls() {
    return (fields[kind] || []).map((field) => {
      const value = read(draft, field.key),
        text = Array.isArray(value)
          ? value.join(field.type === "paragraphs" ? "\n\n" : "\n")
          : String(value ?? "");
      const change = (text: string) =>
        edit(
          field.key,
          field.type === "number"
            ? Number(text)
            : field.type === "nullableNumber"
              ? text
                ? Number(text)
                : null
              : field.type === "nullableDate"
                ? text || null
                : ["array", "paragraphs"].includes(field.type || "")
                  ? text.split(field.type === "paragraphs" ? /\n\s*\n/ : /\n/)
                  : text,
        );
      if (field.type === "markdown")
        return (
          <Editor
            key={field.key}
            value={text}
            onChange={(value) => edit(field.key, value)}
          />
        );
      return (
        <label
          className={
            "field " +
            (["textarea", "array", "paragraphs"].includes(field.type || "")
              ? "wide"
              : "")
          }
          key={field.key}
        >
          <span>{field.label}</span>
          {field.choices ? (
            <select value={text} onChange={(e) => change(e.target.value)}>
              {field.choices.map((value) => (
                <option key={value} value={value}>
                  {value || "Unspecified"}
                </option>
              ))}
            </select>
          ) : ["textarea", "array", "paragraphs"].includes(field.type || "") ? (
            <textarea
              required={
                field.required ||
                (field.key === "image.altText" &&
                  Boolean(read(draft, "image.url")))
              }
              value={text}
              onChange={(e) => change(e.target.value)}
            />
          ) : (
            <input
              required={
                field.required ||
                (field.key === "image.altText" &&
                  Boolean(read(draft, "image.url")))
              }
              disabled={field.key === "slug" && draft.status === "Published"}
              type={
                field.type?.includes("Number")
                  ? "number"
                  : field.type === "nullableDate" || field.type === "date"
                    ? "text"
                    : field.type
              }
              pattern={
                field.type?.toLowerCase().includes("date")
                  ? "[0-9]{4}(-[0-9]{2}(-[0-9]{2})?)?"
                  : undefined
              }
              placeholder={
                field.type?.toLowerCase().includes("date")
                  ? "YYYY, YYYY-MM or YYYY-MM-DD"
                  : undefined
              }
              min={
                field.type?.toLowerCase().includes("number")
                  ? field.key === "durationHours"
                    ? 1
                    : 0
                  : undefined
              }
              value={text}
              onChange={(e) => change(e.target.value)}
            />
          )}
        </label>
      );
    });
  }
  if (!ready) return <main className="content">Loading session…</main>;
  if (resource === "login")
    return (
      <main className="login">
        <form
          className="panel login-card stack"
          onSubmit={(e) => {
            e.preventDefault();
            const form = new FormData(e.currentTarget);
            void run(async () => {
              await request("/auth/login", "POST", {
                username: form.get("username"),
                password: form.get("password"),
              });
              router.replace("/admin/articles");
            });
          }}
        >
          <h1>Sign in</h1>
          <p>Manage your portfolio content.</p>
          <label>
            Username
            <input name="username" autoComplete="username" required />
          </label>
          <label>
            Password
            <input
              type="password"
              name="password"
              autoComplete="current-password"
              required
            />
          </label>
          {error && <p role="alert">{error}</p>}
          <button disabled={busy} className="button primary">
            Sign in
          </button>
        </form>
      </main>
    );
  if (!me)
    return (
      <main className="content">
        <p role="alert">{error || "Loading permissions…"}</p>
        {error && (
          <button className="button primary" onClick={() => location.reload()}>
            Retry connection
          </button>
        )}
      </main>
    );
  return (
    <div className="layout">
      <aside className="sidebar">
        <div className="brand">
          <div>
            <strong>Nikoo Asadnejad</strong>
            <small>Portfolio admin</small>
          </div>
        </div>
        <nav className="nav" aria-label="Administration">
          {["articles", "projects", "skills", "profile", "resume"]
            .filter((key) => can(key + ".read"))
            .map((key) => (
              <a
                key={key}
                href={"/admin/" + key}
                aria-current={key === resource ? "page" : undefined}
                onClick={(e) => {
                  e.preventDefault();
                  navigate("/admin/" + key);
                }}
              >
                {labels[key]}
              </a>
            ))}
        </nav>
        <footer>
          <button
            className="button secondary"
            disabled={busy}
            onClick={() =>
              void run(async () => {
                if (
                  hasUnsavedChanges &&
                  !confirm("Discard unsaved changes and sign out?")
                )
                  return;
                await request("/auth/logout", "POST");
                setMe(undefined);
                router.replace("/admin/login");
              })
            }
          >
            Sign out
          </button>
        </footer>
      </aside>
      <main>
        <div className="topbar">
          Admin / {labels[resource]}
          <span>{me.user.displayName}</span>
        </div>
        <div className="content">
          {collectionEditor && (
            <button
              className="button secondary collection-back"
              type="button"
              onClick={() => navigate("/admin/" + resource)}
            >
              ← All {labels[resource].toLowerCase()}
            </button>
          )}
          <header className="page-head">
            <h1>{labels[resource] || "Admin"}</h1>
          </header>
          {error && (
            <div role="alert" className="notice">
              {error}{" "}
              <button
                type="button"
                className="button small"
                onClick={() => {
                  if (!dirty || confirm("Discard input and reload?"))
                    void load();
                }}
              >
                Reload
              </button>
            </div>
          )}
          {message && (
            <div role="status" className="notice">
              {message}
            </div>
          )}
          {me.user.mustChangePassword ? (
            <form
              className="panel panel-body stack"
              onSubmit={(e) => {
                e.preventDefault();
                const form = new FormData(e.currentTarget);
                void run(async () => {
                  await request("/auth/password", "PUT", {
                    currentPassword: form.get("currentPassword"),
                    newPassword: form.get("newPassword"),
                  });
                  router.replace("/admin/login");
                });
              }}
            >
              <h2>Change your password</h2>
              <label>
                Current password
                <input
                  name="currentPassword"
                  type="password"
                  autoComplete="current-password"
                  required
                />
              </label>
              <label>
                New password
                <input
                  name="newPassword"
                  type="password"
                  autoComplete="new-password"
                  required
                />
              </label>
              <button disabled={busy} className="button primary">
                Save password
              </button>
            </form>
          ) : (
            <>
              {resource === "resume" && (
                <nav className="row" aria-label="Resume sections">
                  {[
                    "summary",
                    "experiences",
                    "education",
                    "languages",
                    "skills",
                    "courses",
                  ].map((key) => (
                    <a
                      className="button secondary"
                      key={key}
                      href={"/admin/resume/" + key}
                      aria-current={section === key ? "page" : undefined}
                      onClick={(e) => {
                        e.preventDefault();
                        navigate("/admin/resume/" + key);
                      }}
                    >
                      {labels[key]}
                    </a>
                  ))}
                </nav>
              )}
              {!can(resource + ".read") ? (
                <p role="alert">
                  You do not have permission to view this section.
                </p>
              ) : loading ? (
                <p role="status">Loading records…</p>
              ) : resource === "resume" && section === "skills" ? (
                <div className="stack">
                  <form
                    className="panel panel-body row"
                    onSubmit={(event) => {
                      event.preventDefault();
                      const form = event.currentTarget;
                      const name = String(
                        new FormData(form).get("groupName") || "",
                      );
                      void run(async () => {
                        await request(
                          "/resume/skills/groups",
                          "POST",
                          {
                            name,
                            displayOrder: refs?.skillGroups.length || 0,
                            skillIds: [],
                          },
                          refs?.resumeVersion,
                        );
                        form.reset();
                        await load();
                        setMessage("Skill group created.");
                      });
                    }}
                  >
                    <label>
                      New skill group
                      <input name="groupName" required />
                    </label>
                    <button
                      className="button primary"
                      disabled={busy || !refs || !can("resume.update")}
                    >
                      Add group
                    </button>
                  </form>
                  {refs?.skillGroups.map((group) => (
                    <section className="panel panel-body stack" key={group.id}>
                      <h2>{group.name}</h2>
                      <SkillPicker
                        ids={group.skillIds || []}
                        disabled={busy || !can("resume.update")}
                        onChange={(ids) =>
                          void run(async () => {
                            await request(
                              "/resume/skills",
                              "PATCH",
                              {
                                groupId: group.id,
                                add: ids.filter(
                                  (id) => !group.skillIds.includes(id),
                                ),
                                remove: group.skillIds.filter(
                                  (id) => !ids.includes(id),
                                ),
                              },
                              refs.resumeVersion,
                            );
                            await load();
                            setMessage("Resume skills updated.");
                          })
                        }
                      />
                    </section>
                  ))}
                  {!refs?.skillGroups.length && (
                    <p>No skill groups exist in this Resume.</p>
                  )}
                </div>
              ) : (
                <div
                  className={singleton || fullPageCollection ? "stack" : "grid"}
                >
                  {!singleton && !collectionEditor && (
                    <section className="panel">
                      <div
                        className={
                          fullPageCollection ? "collection-controls" : "filter"
                        }
                      >
                        <form
                          className="row"
                          onSubmit={(e) => {
                            e.preventDefault();
                            if (!dirty || confirm("Discard changes?")) {
                              setSearch(
                                String(
                                  new FormData(e.currentTarget).get("search") ||
                                    "",
                                ),
                              );
                              setPage(1);
                            }
                          }}
                        >
                          <input
                            aria-label="Search records"
                            placeholder={
                              "Search " + labels[resource].toLowerCase()
                            }
                            name="search"
                            defaultValue={search}
                          />
                          <button className="button small">Search</button>
                        </form>
                        <button
                          type="button"
                          className="button primary"
                          disabled={
                            busy ||
                            !can(resource + (child ? ".update" : ".create"))
                          }
                          onClick={() => {
                            if (!dirty || confirm("Discard changes?")) {
                              if (child) {
                                setDraft(defaults(kind));
                                setDirty(false);
                              } else navigate("/admin/" + resource + "/new");
                            }
                          }}
                        >
                          + New
                        </button>
                      </div>
                      {["articles", "projects"].includes(resource) && (
                        <label className="filter">
                          Status on this page
                          <select
                            value={statusFilter}
                            onChange={(event) =>
                              setStatusFilter(event.target.value)
                            }
                          >
                            <option value="">All statuses</option>
                            {["Draft", "Published", "Archived"].map(
                              (status) => (
                                <option key={status}>{status}</option>
                              ),
                            )}
                          </select>
                        </label>
                      )}
                      {fullPageCollection ? (
                        <ContentTable
                          key={resource + page + search + statusFilter}
                          records={visibleItems}
                          resource={resource}
                          disabled={busy}
                          onEdit={(id) =>
                            navigate("/admin/" + resource + "/" + id)
                          }
                        />
                      ) : (
                        <div className="list">
                          {visibleItems.map((item) => (
                            <button
                              type="button"
                              className="record"
                              key={String(item.id)}
                              aria-pressed={draft.id === item.id}
                              disabled={busy}
                              onClick={() => {
                                if (child) void select(item);
                                else
                                  navigate(
                                    "/admin/" + resource + "/" + item.id,
                                  );
                              }}
                            >
                              <strong>{name(item)}</strong>
                              <small>
                                {String(item.status || item.level || "")}
                              </small>
                            </button>
                          ))}
                          {!visibleItems.length && (
                            <p>No matching records on this page.</p>
                          )}
                        </div>
                      )}
                      {!child && (
                        <div className="panel-foot row">
                          <button
                            className="button small"
                            disabled={page === 1 || dirty}
                            onClick={() => setPage(page - 1)}
                          >
                            Previous
                          </button>
                          <span>Page {page}</span>
                          <button
                            className="button small"
                            disabled={page * 20 >= total || dirty}
                            onClick={() => setPage(page + 1)}
                          >
                            Next
                          </button>
                        </div>
                      )}
                    </section>
                  )}
                  {(!fullPageCollection || collectionEditor) && (
                    <form className="panel" onSubmit={save}>
                      <div className="panel-head row between">
                        <h2>
                          {draft.id ? "Edit" : "Add"} {labels[kind] || kind}
                        </h2>
                        <span>{String(draft.status || "")}</span>
                      </div>
                      <fieldset
                        disabled={busy || !writable}
                        className="panel-body fields"
                      >
                        {controls()}
                        {resource === "projects" && (
                          <>
                            <div className="wide">
                              <h3>Technologies</h3>
                              <SkillPicker
                                ids={(draft.skillIds as string[]) || []}
                                onChange={(ids) => {
                                  edit("skillIds", ids);
                                  edit(
                                    "featuredSkillIds",
                                    (
                                      (draft.featuredSkillIds as string[]) || []
                                    ).filter((id) => ids.includes(id)),
                                  );
                                }}
                              />
                            </div>
                            <div className="wide">
                              <h3>Featured technologies</h3>
                              {((draft.skillIds as string[]) || []).map(
                                (id) => (
                                  <label className="check" key={id}>
                                    <input
                                      type="checkbox"
                                      checked={(
                                        (draft.featuredSkillIds as string[]) ||
                                        []
                                      ).includes(id)}
                                      onChange={(e) =>
                                        edit(
                                          "featuredSkillIds",
                                          e.target.checked
                                            ? [
                                                ...((draft.featuredSkillIds as string[]) ||
                                                  []),
                                                id,
                                              ]
                                            : (
                                                (draft.featuredSkillIds as string[]) ||
                                                []
                                              ).filter((value) => value !== id),
                                        )
                                      }
                                    />
                                    <SkillName id={id} />
                                  </label>
                                ),
                              )}
                            </div>
                          </>
                        )}
                        {resource === "profile" && (
                          <>
                            <div className="wide">
                              <h3>Homepage skills</h3>
                              <SkillPicker
                                ids={
                                  (draft.highlightSkillIds as string[]) || []
                                }
                                onChange={(ids) =>
                                  edit("highlightSkillIds", ids)
                                }
                              />
                            </div>
                            <PortraitUpload
                              url={String(read(draft, "image.url") || "")}
                              alt={String(read(draft, "image.altText") || "")}
                              disabled={!can("assets.create")}
                              onPending={setPortraitPending}
                              onUploaded={(url) => edit("image.url", url)}
                            />
                          </>
                        )}
                        {resource === "articles" &&
                          (String(draft.mediumUrl || "") &&
                          !String(draft.body || "").trim() ? (
                            <p className="wide hint">
                              External article. The portfolio listing links to
                              Medium.
                            </p>
                          ) : (
                            <div className="wide search-preview">
                              <strong>
                                {String(
                                  read(draft, "metadata.seoTitle") ||
                                    draft.title ||
                                    "Article title",
                                )}
                              </strong>
                              <p>
                                {publicSite}/articles/
                                {String(draft.slug || "{slug}")}/
                              </p>
                              <p>
                                {String(
                                  read(draft, "metadata.seoDescription") ||
                                    draft.description ||
                                    "",
                                )}
                              </p>
                            </div>
                          ))}
                      </fieldset>
                      <div className="panel-foot actions">
                        <button
                          className="button primary"
                          disabled={busy || !writable || portraitPending}
                        >
                          Save {draft.status === "Draft" ? "draft" : "changes"}
                        </button>
                        {["articles", "projects"].includes(resource) &&
                          draft.id &&
                          ["publish", "unpublish", "archive"]
                            .filter((action) =>
                              action === "unpublish"
                                ? draft.status === "Published"
                                : action === "publish"
                                  ? draft.status !== "Published"
                                  : draft.status !== "Archived",
                            )
                            .map((action) => (
                              <button
                                type="button"
                                className="button secondary"
                                key={action}
                                disabled={
                                  busy || dirty || !can(resource + ".publish")
                                }
                                onClick={() =>
                                  void run(async () => {
                                    const result = await request<RecordData>(
                                      endpoint + "/" + draft.id + "/" + action,
                                      "POST",
                                      undefined,
                                      draft.version,
                                    );
                                    setDraft(result);
                                    setItems((old) =>
                                      old.map((item) =>
                                        item.id === result.id ? result : item,
                                      ),
                                    );
                                    setMessage(
                                      "Content " +
                                        action +
                                        " succeeded. Public visibility follows the website rebuild.",
                                    );
                                  })
                                }
                              >
                                {action}
                              </button>
                            ))}
                        {child && draft.id && (
                          <button
                            className="button secondary danger"
                            type="button"
                            disabled={busy || !can("resume.update")}
                            onClick={() => {
                              if (confirm("Remove this entry?"))
                                void run(async () => {
                                  await request(
                                    endpoint + "/" + draft.id,
                                    "DELETE",
                                    undefined,
                                    version,
                                  );
                                  await load();
                                  setMessage("Entry removed.");
                                });
                            }}
                          >
                            Remove
                          </button>
                        )}
                      </div>
                    </form>
                  )}
                </div>
              )}
              {can("profile.read") && <PublishingStatus revision={message} />}
              {resource === "profile" && (
                <ContactForm
                  permissions={me.permissions}
                  onDirty={setContactDirty}
                />
              )}
            </>
          )}
        </div>
      </main>
    </div>
  );
}
