"use client";

import { useEffect, useState } from "react";
import dynamic from "next/dynamic";
import { api, FileItem } from "@/lib/api";

const Editor = dynamic(() => import("@monaco-editor/react"), { ssr: false });

interface Props {
  item: FileItem;
  onSaved?: (item: FileItem) => void;
  selectedLine?: number;
  onLineSelect?: (line: number) => void;
}

export default function FileEditor({ item, onSaved, selectedLine, onLineSelect }: Props) {
  const [content, setContent] = useState<string>("");
  const [original, setOriginal] = useState<string>("");
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    api
      .getFileContent(item.id)
      .then((text) => {
        setContent(text);
        setOriginal(text);
        setLoading(false);
      })
      .catch((err) => {
        setError(err.message);
        setLoading(false);
      });
  }, [item.id, item.version_count]);

  const handleSave = async () => {
    setSaving(true);
    setError("");
    try {
      const updated = await api.updateFileContent(item.id, content);
      setOriginal(content);
      onSaved?.(updated);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Save failed");
    } finally {
      setSaving(false);
    }
  };

  const language = getLanguage(item.name);
  const isDirty = content !== original;

  if (loading) {
    return <div className="p-8 text-center">Loading file...</div>;
  }

  return (
    <div className="flex flex-1 flex-col">
      <div className="flex items-center justify-between border-b border-zinc-200 px-4 py-2 dark:border-zinc-800">
        <div>
          <span className="font-medium">{item.name}</span>
          {isDirty && <span className="ml-2 text-sm text-amber-600">● unsaved</span>}
        </div>
        <button
          onClick={handleSave}
          disabled={saving || !isDirty}
          className="rounded-lg bg-foreground px-4 py-1.5 text-sm font-medium text-background disabled:opacity-50"
        >
          {saving ? "Saving..." : "Save"}
        </button>
      </div>

      {error && (
        <div className="mx-4 mt-4 rounded-lg bg-red-50 px-4 py-2 text-sm text-red-600 dark:bg-red-950 dark:text-red-400">
          {error}
        </div>
      )}

      <div className="flex-1">
        <Editor
          height="100%"
          language={language}
          value={content}
          theme="vs-dark"
          onChange={(value) => setContent(value || "")}
          onMount={(editor) => {
            editor.onMouseDown((e) => {
              if (e.target.type === 6 /* GUTTER_GLYPH_MARGIN */ || e.target.type === 2 /* GUTTER_LINE_NUMBERS */) {
                const line = e.target.position?.lineNumber;
                if (line) {
                  onLineSelect?.(line);
                }
              }
            });
            if (selectedLine) {
              editor.revealLineInCenter(selectedLine);
            }
          }}
          options={{
            minimap: { enabled: false },
            automaticLayout: true,
            scrollBeyondLastLine: false,
            glyphMargin: true,
            lineNumbers: "on",
          }}
        />
      </div>
    </div>
  );
}

function getLanguage(filename: string): string {
  const ext = filename.split(".").pop()?.toLowerCase() || "";
  const map: Record<string, string> = {
    go: "go",
    ts: "typescript",
    tsx: "typescript",
    js: "javascript",
    jsx: "javascript",
    py: "python",
    rs: "rust",
    java: "java",
    c: "c",
    cpp: "cpp",
    h: "cpp",
    cs: "csharp",
    rb: "ruby",
    php: "php",
    swift: "swift",
    kt: "kotlin",
    scala: "scala",
    sh: "shell",
    bash: "shell",
    zsh: "shell",
    json: "json",
    yaml: "yaml",
    yml: "yaml",
    toml: "toml",
    xml: "xml",
    html: "html",
    css: "css",
    scss: "scss",
    md: "markdown",
    sql: "sql",
    dockerfile: "dockerfile",
  };
  return map[ext] || "plaintext";
}
