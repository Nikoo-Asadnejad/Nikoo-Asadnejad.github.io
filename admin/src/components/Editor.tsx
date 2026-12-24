"use client";
import { useRef, useState } from "react";
import Markdown from "react-markdown";
import remarkGfm from "remark-gfm";
export default function Editor({
  value,
  onChange,
}: {
  value: string;
  onChange: (value: string) => void;
}) {
  const [preview, setPreview] = useState(false);
  const input = useRef<HTMLTextAreaElement>(null);
  function insert(before: string, after = "") {
    const el = input.current;
    if (!el) return;
    const start = el.selectionStart,
      end = el.selectionEnd;
    onChange(
      value.slice(0, start) +
        before +
        (value.slice(start, end) || "text") +
        after +
        value.slice(end),
    );
    el.focus();
  }
  return (
    <div className="editor wide">
      <div className="editor-bar row">
        <button
          type="button"
          className="tab"
          onClick={() => setPreview(false)}
          aria-pressed={!preview}
        >
          Write
        </button>
        <button
          type="button"
          className="tab"
          onClick={() => setPreview(true)}
          aria-pressed={preview}
        >
          Preview
        </button>
        {!preview && (
          <>
            {[
              ["Heading", "## ", ""],
              ["Bold", "**", "**"],
              ["List", "- ", ""],
              ["Code", "`", "`"],
              ["Link", "[", "](https://example.com)"],
            ].map(([label, before, after]) => (
              <button
                className="tool"
                key={label}
                type="button"
                onClick={() => insert(before, after)}
              >
                {label}
              </button>
            ))}
          </>
        )}
      </div>
      {preview ? (
        <div className="markdown">
          <Markdown remarkPlugins={[remarkGfm]} skipHtml>
            {value}
          </Markdown>
        </div>
      ) : (
        <textarea
          aria-label="Article body"
          ref={input}
          value={value}
          onChange={(event) => onChange(event.target.value)}
        />
      )}
    </div>
  );
}
