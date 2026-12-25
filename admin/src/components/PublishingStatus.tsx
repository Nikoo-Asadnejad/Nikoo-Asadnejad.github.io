"use client";
import { useEffect, useState } from "react";
import { request } from "../lib/api";
import type { PublishingJob } from "../lib/contracts";
export default function PublishingStatus({ revision }: { revision: string }) {
  const [jobs, setJobs] = useState<PublishingJob[]>([]);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  async function load() {
    try {
      setJobs(await request<PublishingJob[]>("/publishing/jobs"));
      setError("");
    } catch (error) {
      setError(
        error instanceof Error
          ? error.message
          : "Unable to load publication status.",
      );
    } finally {
      setBusy(false);
    }
  }
  useEffect(() => {
    let alive = true;
    request<PublishingJob[]>("/publishing/jobs")
      .then((result) => {
        if (alive) setJobs(result);
      })
      .catch((error) => {
        if (alive) setError(error.message);
      });
    return () => {
      alive = false;
    };
  }, [revision]);
  const latest = jobs[0];
  const descriptions: Record<string, string> = {
    Pending: "Website rebuild trigger pending.",
    Triggered:
      "Website rebuild trigger accepted. Check the build provider for completion.",
    Failed: "Website rebuild trigger failed.",
  };
  return (
    <section
      className="panel panel-body row between publication-status"
      aria-label="Publication status"
    >
      <div>
        <h2>Publication status</h2>
        <p>
          {error ||
            (latest
              ? descriptions[latest.status] || latest.status
              : "No website rebuild requests.")}
        </p>
      </div>
      <button
        className="button secondary"
        type="button"
        disabled={busy}
        onClick={() => {
          setBusy(true);
          void load();
        }}
      >
        Refresh status
      </button>
    </section>
  );
}
