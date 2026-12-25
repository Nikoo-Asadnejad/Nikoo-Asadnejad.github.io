"use client";
import Link from "next/link";
import { FormEvent, useCallback, useEffect, useState } from "react";
import { request, ApiError } from "../lib/api";
import type { RecordData } from "../lib/fields";
type References = { resumeVersion: number; contactIds: string[] };
export default function ContactForm({
  permissions,
  onDirty,
}: {
  permissions: string[];
  onDirty: (dirty: boolean) => void;
}) {
  const [references, setReferences] = useState<References>();
  const [contact, setContact] = useState<RecordData>({
    email: "",
    phone: "",
    linkIds: [],
  });
  const [busy, setBusy] = useState(true);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [resumeMissing, setResumeMissing] = useState(false);
  const can = (permission: string) => permissions.includes(permission);
  const fetchContact = useCallback(async () => {
    const refs = await request<References>("/resume/references");
    const item = refs.contactIds[0]
      ? await request<RecordData>("/contacts/" + refs.contactIds[0])
      : undefined;
    return { refs, item };
  }, []);
  const applyContact = useCallback(
    ({ refs, item }: Awaited<ReturnType<typeof fetchContact>>) => {
      setReferences(refs);
      setResumeMissing(false);
      if (item) setContact(item);
      onDirty(false);
      setError("");
      setBusy(false);
    },
    [onDirty],
  );
  const reportError = useCallback((error: unknown) => {
    if (error instanceof ApiError && error.status === 404)
      setResumeMissing(true);
    else
      setError(
        error instanceof Error
          ? error.message
          : "Unable to load public contact.",
      );
    setBusy(false);
  }, []);
  async function load() {
    try {
      applyContact(await fetchContact());
    } catch (error) {
      reportError(error);
    }
  }
  useEffect(() => {
    if (
      !permissions.includes("contacts.read") ||
      !permissions.includes("resume.read")
    )
      return;
    let alive = true;
    fetchContact()
      .then((result) => {
        if (alive) applyContact(result);
      })
      .catch((error) => {
        if (alive) reportError(error);
      });
    return () => {
      alive = false;
    };
  }, [permissions, fetchContact, applyContact, reportError]);
  async function save(event: FormEvent) {
    event.preventDefault();
    if (!references || busy) return;
    setBusy(true);
    setError("");
    setMessage("");
    try {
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
      if (!references.contactIds.length) {
        const result = await request<{ version: number }>(
          "/resume/contacts",
          "PATCH",
          { add: [saved.id], remove: [] },
          references.resumeVersion,
        );
        setReferences({
          resumeVersion: result.version,
          contactIds: [String(saved.id)],
        });
      }
      onDirty(false);
      setMessage("Public contact saved.");
    } catch (error) {
      setError(
        error instanceof Error ? error.message : "Unable to save contact.",
      );
    } finally {
      setBusy(false);
    }
  }
  if (!can("contacts.read") || !can("resume.read")) return null;
  return (
    <form className="panel panel-body stack" onSubmit={save}>
      <h2>Public contact</h2>
      {resumeMissing ? (
        <p>
          Create the Resume first to attach public contact details.{" "}
          <Link className="text-link" href="/admin/resume/summary">
            Open Resume
          </Link>
        </p>
      ) : (
        <>
          <fieldset
            disabled={
              busy || !can(contact.id ? "contacts.update" : "contacts.create")
            }
            className="fields"
          >
            <label className="field">
              Email
              <input
                type="email"
                value={String(contact.email || "")}
                onChange={(event) => {
                  setContact({ ...contact, email: event.target.value });
                  onDirty(true);
                }}
              />
            </label>
            <label className="field">
              Phone
              <input
                type="tel"
                value={String(contact.phone || "")}
                onChange={(event) => {
                  setContact({ ...contact, phone: event.target.value });
                  onDirty(true);
                }}
              />
            </label>
          </fieldset>
          <button
            className="button primary"
            disabled={
              busy ||
              !references ||
              !can(contact.id ? "contacts.update" : "contacts.create") ||
              (!references.contactIds.length && !can("resume.update"))
            }
          >
            Save contact
          </button>
        </>
      )}
      {error && (
        <div role="alert">
          <p>{error}</p>
          <button
            className="button secondary"
            type="button"
            disabled={busy}
            onClick={() => {
              if (
                confirm(
                  "Reload contact details and discard unsaved contact input?",
                )
              )
                void load();
            }}
          >
            Reload contact
          </button>
        </div>
      )}
      {message && <p role="status">{message}</p>}
    </form>
  );
}
