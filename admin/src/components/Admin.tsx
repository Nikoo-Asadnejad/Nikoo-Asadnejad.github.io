"use client";
import { FormEvent, useCallback, useEffect, useRef, useState } from "react";
import { usePathname, useRouter } from "next/navigation";
import { ApiError, refresh, request } from "../lib/api";
import {
  defaults,
  fields,
  read,
  RecordData,
  Value,
  write,
} from "../lib/fields";
import SkillPicker from "./SkillPicker";
import Editor from "./Editor";
import SkillName from "./SkillName";
type Me = {
  user: {
    displayName: string;
    mustChangePassword: boolean;
  };
  permissions: string[];
};
type Result = {
  items: RecordData[];
  total: number;
  resumeVersion?: number;
};
type References = {
  resumeVersion: number;
  contactIds: string[];
  skillGroups: {
    id: string;
    name: string;
    skillIds: string[];
  }[];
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
    [ready, setReady] = useState(false),
    [busy, setBusy] = useState(false),
    [loading, setLoading] = useState(false);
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
  const [contact, setContact] = useState<RecordData>({
    email: "",
    phone: "",
    linkIds: [],
  });
  const can = (permission: string) => !!me?.permissions.includes(permission);
  const writable = can(resource + (draft.id || child ? ".update" : ".create"));
  async function run(work: () => Promise<void>) {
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
    if (!dirty || confirm("Discard unsaved changes?")) {
      setDirty(false);
      router.push(url);
    }
  }
  useEffect(() => {
    const unload = (e: BeforeUnloadEvent) => {
      if (dirty) e.preventDefault();
    };
    window.addEventListener("beforeunload", unload);
    return () => window.removeEventListener("beforeunload", unload);
  }, [dirty]);
  useEffect(() => {
    if (resource === "login") {
      setReady(true);
      return;
    }
    let alive = true;
    refresh()
      .then(() => request<Me>("/auth/me"))
      .then((result) => {
        if (alive) {
          setMe(result);
          setReady(true);
        }
      })
      .catch(() => {
        if (alive) router.replace("/admin/login");
      });
    return () => {
      alive = false;
    };
  }, [resource, router]);
  const loadGeneration = useRef(0);
  useEffect(
    () => () => {
      loadGeneration.current++;
    },
    [],
  );
  const load = useCallback(async () => {
    const generation = ++loadGeneration.current;
    setLoading(true);
    setError("");
    try {
      if (resource === "resume" && section === "skills") {
        const result = await request<References>("/resume/references");
        if (generation !== loadGeneration.current) return;
        setRefs(result);
        setVersion(result.resumeVersion);
      } else if (singleton) {
        try {
          const result = await request<RecordData>(endpoint);
          if (generation !== loadGeneration.current) return;
          setDraft(result);
          setVersion(result.version);
        } catch (e) {
          if (e instanceof ApiError && e.status === 404) {
            setDraft(defaults(kind));
            setVersion(undefined);
          } else throw e;
        }
      } else {
        const result = await request<Result>(
          endpoint +
            "?page=" +
            page +
            "&limit=20&search=" +
            encodeURIComponent(search),
        );
        if (generation !== loadGeneration.current) return;
        setItems(result.items || []);
        setTotal(result.total || 0);
        setVersion(result.resumeVersion);
        if (recordId && recordId !== "new") {
          const detail = await request<RecordData>(endpoint + "/" + recordId);
          if (generation !== loadGeneration.current) return;
          setDraft(detail);
          setVersion(detail.version);
        } else setDraft(defaults(kind));
      }
      setDirty(false);
    } catch (e) {
      setError(e instanceof Error ? e.message : "Unable to load records.");
    } finally {
      setLoading(false);
    }
  }, [resource, section, singleton, endpoint, kind, page, search, recordId]);
  useEffect(() => {
    if (!ready || !me || me.user.mustChangePassword) return;
    void load();
  }, [ready, me, load]);
  useEffect(() => {
    if (
      resource !== "profile" ||
      !me ||
      !me.permissions.includes("contacts.read") ||
      !me.permissions.includes("resume.read")
    )
      return;
    let alive = true;
    request<References>("/resume/references")
      .then(async (result) => {
        const value = result.contactIds[0]
          ? await request<RecordData>("/contacts/" + result.contactIds[0])
          : { email: "", phone: "", linkIds: [] };
        if (alive) {
          setRefs(result);
          setContact(value);
        }
      })
      .catch((e) => {
        if (alive) setError(e.message);
      });
    return () => {
      alive = false;
    };
  }, [resource, me]);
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
    await run(async () => {
      let payload: RecordData = {};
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
      setMessage("Saved. Public changes appear after the website rebuild.");
      if (!singleton) {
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
              required={field.required}
              value={text}
              onChange={(e) => change(e.target.value)}
            />
          ) : (
            <input
              required={field.required}
              type={
                field.type?.includes("Number")
                  ? "number"
                  : field.type === "nullableDate"
                    ? "date"
                    : field.type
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
  if (!me) return <main className="content">Loading permissions…</main>;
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
              {loading ? (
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
                <div className={singleton ? "stack" : "grid"}>
                  {!singleton && (
                    <section className="panel">
                      <div className="filter">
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
                            name="search"
                            defaultValue={search}
                          />
                          <button className="button small">Search</button>
                        </form>
                        <button
                          type="button"
                          className="button primary"
                          disabled={busy}
                          onClick={() => {
                            if (!dirty || confirm("Discard changes?")) {
                              setDraft(defaults(kind));
                              setDirty(false);
                            }
                          }}
                        >
                          + New
                        </button>
                      </div>
                      <div className="list">
                        {items.map((item) => (
                          <button
                            type="button"
                            className="record"
                            key={String(item.id)}
                            aria-pressed={draft.id === item.id}
                            onClick={() => void select(item)}
                          >
                            <strong>{name(item)}</strong>
                            <small>
                              {String(item.status || item.level || "")}
                            </small>
                          </button>
                        ))}
                        {!items.length && <p>No records found.</p>}
                      </div>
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
                            {((draft.skillIds as string[]) || []).map((id) => (
                              <label className="check" key={id}>
                                <input
                                  type="checkbox"
                                  checked={(
                                    (draft.featuredSkillIds as string[]) || []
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
                            ))}
                          </div>
                        </>
                      )}
                      {resource === "profile" && (
                        <>
                          {read(draft, "image.url") && (
                            <img
                              className="portrait"
                              src={String(read(draft, "image.url"))}
                              alt={String(
                                read(draft, "image.altText") ||
                                  "Profile preview",
                              )}
                            />
                          )}
                          <div className="wide">
                            <h3>Homepage skills</h3>
                            <SkillPicker
                              ids={(draft.highlightSkillIds as string[]) || []}
                              onChange={(ids) => edit("highlightSkillIds", ids)}
                            />
                          </div>
                          <label className="wide">
                            Upload portrait (PNG or JPEG, up to 5 MiB)
                            <input
                              type="file"
                              accept="image/png,image/jpeg"
                              disabled={!can("assets.create")}
                              onChange={(e) => {
                                const file = e.target.files?.[0];
                                if (file)
                                  void run(async () => {
                                    if (file.size > 5 * 1024 * 1024)
                                      throw new Error("Image exceeds 5 MiB.");
                                    const result = await request<{
                                      url: string;
                                    }>("/assets", "POST", file);
                                    edit("image.url", result.url);
                                    setMessage(
                                      "Uploaded. Save profile to attach the image.",
                                    );
                                  });
                              }}
                            />
                          </label>
                        </>
                      )}
                      {resource === "articles" && (
                        <div className="wide search-preview">
                          <strong>
                            {String(
                              read(draft, "metadata.seoTitle") ||
                                draft.title ||
                                "Article title",
                            )}
                          </strong>
                          <p>/articles/{String(draft.slug || "{slug}")}/</p>
                          <p>
                            {String(
                              read(draft, "metadata.seoDescription") ||
                                draft.description ||
                                "",
                            )}
                          </p>
                        </div>
                      )}
                    </fieldset>
                    <div className="panel-foot actions">
                      <button
                        className="button primary"
                        disabled={busy || !writable}
                      >
                        Save {draft.status === "Draft" ? "draft" : "changes"}
                      </button>
                      {["articles", "projects"].includes(resource) &&
                        draft.id &&
                        ["publish", "unpublish", "archive"].map((action) => (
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
                                setMessage("Content " + action + " succeeded.");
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
                </div>
              )}
              {resource === "profile" && refs && can("contacts.read") && (
                <form
                  className="panel panel-body stack"
                  onSubmit={(e) => {
                    e.preventDefault();
                    void run(async () => {
                      const saved = await request<RecordData>(
                        contact.id ? "/contacts/" + contact.id : "/contacts",
                        contact.id ? "PATCH" : "POST",
                        {
                          email: contact.email,
                          phone: contact.phone,
                          linkIds: contact.linkIds || [],
                        },
                        contact.version,
                      );
                      setContact(saved);
                      if (!refs.contactIds.length) {
                        const result = await request<{
                          version: number;
                        }>(
                          "/resume/contacts",
                          "PATCH",
                          { add: [saved.id], remove: [] },
                          refs.resumeVersion,
                        );
                        setRefs({
                          ...refs,
                          resumeVersion: result.version,
                          contactIds: [String(saved.id)],
                        });
                      }
                      setMessage("Public contact saved.");
                    });
                  }}
                >
                  <h2>Public contact</h2>
                  <label>
                    Email
                    <input
                      type="email"
                      value={String(contact.email || "")}
                      onChange={(e) =>
                        setContact({ ...contact, email: e.target.value })
                      }
                    />
                  </label>
                  <label>
                    Phone
                    <input
                      type="tel"
                      value={String(contact.phone || "")}
                      onChange={(e) =>
                        setContact({ ...contact, phone: e.target.value })
                      }
                    />
                  </label>
                  <button
                    className="button primary"
                    disabled={
                      busy ||
                      !can("contacts." + (contact.id ? "update" : "create")) ||
                      (!refs.contactIds.length && !can("resume.update"))
                    }
                  >
                    Save contact
                  </button>
                </form>
              )}
            </>
          )}
        </div>
      </main>
    </div>
  );
}
