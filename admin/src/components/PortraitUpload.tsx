"use client";
import Image from "next/image";
import { useEffect, useState } from "react";
import { request } from "../lib/api";
import type { AssetReceipt } from "../lib/contracts";
import { publicUrl } from "../lib/publicSite";
export default function PortraitUpload({
  url,
  alt,
  disabled,
  onUploaded,
  onPending,
}: {
  url: string;
  alt: string;
  disabled: boolean;
  onUploaded: (url: string) => void;
  onPending: (pending: boolean) => void;
}) {
  const [file, setFile] = useState<File>();
  const [preview, setPreview] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  useEffect(
    () => () => {
      if (preview) URL.revokeObjectURL(preview);
    },
    [preview],
  );
  const source = preview || (url ? publicUrl(url) : "");
  return (
    <div className="wide stack">
      {source && (
        <Image
          className="portrait"
          unoptimized
          width={88}
          height={88}
          src={source}
          alt={alt || "Profile image preview"}
        />
      )}
      <label className="field">
        Choose portrait (PNG or JPEG, up to 5 MiB)
        <input
          type="file"
          accept="image/png,image/jpeg"
          disabled={disabled || busy}
          onChange={(event) => {
            const selected = event.target.files?.[0];
            setError("");
            if (!selected) return;
            if (
              selected.size > 5 * 1024 * 1024 ||
              !["image/png", "image/jpeg"].includes(selected.type)
            ) {
              setError("Choose a PNG or JPEG up to 5 MiB.");
              return;
            }
            setFile(selected);
            setPreview(URL.createObjectURL(selected));
            onPending(true);
          }}
        />
      </label>
      {file && (
        <div className="actions">
          <button
            className="button secondary"
            type="button"
            disabled={busy || disabled}
            onClick={async () => {
              setBusy(true);
              setError("");
              try {
                const receipt = await request<AssetReceipt>(
                  "/assets",
                  "POST",
                  file,
                );
                onUploaded(receipt.url);
                onPending(false);
                setFile(undefined);
              } catch (error) {
                setError(
                  error instanceof Error
                    ? error.message
                    : "Unable to upload image.",
                );
              } finally {
                setBusy(false);
              }
            }}
          >
            {busy ? "Uploading…" : "Upload selected image"}
          </button>
          <button
            className="button secondary"
            type="button"
            disabled={busy}
            onClick={() => {
              setFile(undefined);
              setPreview("");
              onPending(false);
            }}
          >
            Cancel selection
          </button>
          <p className="hint">
            Upload the image, then save the Profile to attach it.
          </p>
        </div>
      )}
      {error && <p role="alert">{error}</p>}
    </div>
  );
}
