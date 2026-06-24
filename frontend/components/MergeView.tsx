"use client";

import { useEffect, useState } from "react";
import dynamic from "next/dynamic";
import { api, FileVersion, FileItem } from "@/lib/api";

const Editor = dynamic(() => import("@monaco-editor/react"), { ssr: false });

interface Props {
  item: FileItem;
  baseVersion: FileVersion;
  localVersion: FileVersion;
  remoteVersion: FileVersion;
  onDone?: () => void;
}

export default function MergeView({ item, baseVersion, localVersion, remoteVersion, onDone }: Props) {
  const [baseContent, setBaseContent] = useState("");
  const [localContent, setLocalContent] = useState("");
  const [remoteContent, setRemoteContent] = useState("");
  const [result, setResult] = useState("");
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    async function load() {
      try {
        const [base, local, remote] = await Promise.all([
          fetchVersionContent(item.id, baseVersion.id),
          fetchVersionContent(item.id, localVersion.id),
          fetchVersionContent(item.id, remoteVersion.id),
        ]);
        setBaseContent(base);
        setLocalContent(local);
        setRemoteContent(remote);

        const preview = await api.previewMerge(item.id, {
          base_version_id: baseVersion.id,
          local_version_id: localVersion.id,
          remote_version_id: remoteVersion.id,
        });
        setResult(preview.content || "");
        setLoading(false);
      } catch (err: unknown) {
        setError(err instanceof Error ? err.message : "Failed to load merge");
        setLoading(false);
      }
    }
    load();
  }, [item.id, baseVersion.id, localVersion.id, remoteVersion.id]);

  const handleSubmit = async () => {
    setSubmitting(true);
    setError("");
    try {
      await api.submitMerge(item.id, {
        base_version_id: baseVersion.id,
        local_version_id: localVersion.id,
        remote_version_id: remoteVersion.id,
        resolved_content: result,
      });
      onDone?.();
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Merge failed");
    } finally {
      setSubmitting(false);
    }
  };

  const language = getLanguage(item.name);

  if (loading) {
    return <div className="p-8 text-center">Loading merge view...</div>;
  }

  return (
    <div className="flex flex-1 flex-col">
      <div className="flex items-center justify-between border-b border-zinc-200 px-4 py-2 dark:border-zinc-800">
        <div className="font-medium">Merge {item.name}</div>
        <div className="flex gap-2">
          <button
            onClick={onDone}
            className="rounded-lg border border-zinc-300 px-4 py-1.5 text-sm font-medium dark:border-zinc-700"
          >
            Cancel
          </button>
          <button
            onClick={handleSubmit}
            disabled={submitting}
            className="rounded-lg bg-foreground px-4 py-1.5 text-sm font-medium text-background disabled:opacity-50"
          >
            {submitting ? "Saving..." : "Save Merge Result"}
          </button>
        </div>
      </div>

      {error && (
        <div className="mx-4 mt-4 rounded-lg bg-red-50 px-4 py-2 text-sm text-red-600 dark:bg-red-950 dark:text-red-400">
          {error}
        </div>
      )}

      <div className="grid flex-1 grid-cols-2 grid-rows-2 gap-2 p-2">
        <div className="flex flex-col overflow-hidden rounded border border-zinc-200 dark:border-zinc-800">
          <div className="bg-zinc-100 px-3 py-1 text-xs font-medium dark:bg-zinc-900">Base</div>
          <div className="flex-1">
            <Editor
              height="100%"
              language={language}
              value={baseContent}
              theme="vs-dark"
              options={{ readOnly: true, minimap: { enabled: false }, automaticLayout: true, scrollBeyondLastLine: false }}
            />
          </div>
        </div>

        <div className="flex flex-col overflow-hidden rounded border border-zinc-200 dark:border-zinc-800">
          <div className="bg-zinc-100 px-3 py-1 text-xs font-medium dark:bg-zinc-900">Local</div>
          <div className="flex-1">
            <Editor
              height="100%"
              language={language}
              value={localContent}
              theme="vs-dark"
              options={{ readOnly: true, minimap: { enabled: false }, automaticLayout: true, scrollBeyondLastLine: false }}
            />
          </div>
        </div>

        <div className="flex flex-col overflow-hidden rounded border border-zinc-200 dark:border-zinc-800">
          <div className="bg-zinc-100 px-3 py-1 text-xs font-medium dark:bg-zinc-900">Remote</div>
          <div className="flex-1">
            <Editor
              height="100%"
              language={language}
              value={remoteContent}
              theme="vs-dark"
              options={{ readOnly: true, minimap: { enabled: false }, automaticLayout: true, scrollBeyondLastLine: false }}
            />
          </div>
        </div>

        <div className="flex flex-col overflow-hidden rounded border border-zinc-200 dark:border-zinc-800">
          <div className="bg-zinc-100 px-3 py-1 text-xs font-medium dark:bg-zinc-900">Result</div>
          <div className="flex-1">
            <Editor
              height="100%"
              language={language}
              value={result}
              theme="vs-dark"
              onChange={(value) => setResult(value || "")}
              options={{ minimap: { enabled: false }, automaticLayout: true, scrollBeyondLastLine: false }}
            />
          </div>
        </div>
      </div>
    </div>
  );
}

async function fetchVersionContent(itemId: string, versionId: string): Promise<string> {
  const token = typeof window !== "undefined" ? localStorage.getItem("devbox_token") : "";
  const res = await fetch(api.downloadVersionUrl(itemId, versionId), {
    headers: { Authorization: `Bearer ${token || ""}` },
  });
  if (!res.ok) throw new Error("Failed to load version content");
  return res.text();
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
