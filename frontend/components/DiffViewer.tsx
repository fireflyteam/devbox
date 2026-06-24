"use client";

import { useEffect, useState } from "react";
import dynamic from "next/dynamic";
import { api, FileVersion } from "@/lib/api";

const DiffEditor = dynamic(
  () => import("@monaco-editor/react").then((mod) => mod.DiffEditor),
  { ssr: false }
);

interface Props {
  itemId: string;
  versions: FileVersion[];
  onClose: () => void;
}

export default function DiffViewer({ itemId, versions, onClose }: Props) {
  const [leftVersion, setLeftVersion] = useState<string>("");
  const [rightVersion, setRightVersion] = useState<string>("");
  const [leftContent, setLeftContent] = useState<string>("");
  const [rightContent, setRightContent] = useState<string>("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (versions.length >= 2) {
      setLeftVersion(versions[versions.length - 1].id);
      setRightVersion(versions[0].id);
    }
  }, [versions]);

  useEffect(() => {
    if (!leftVersion || !rightVersion) return;

    setLoading(true);
    setError("");

    Promise.all([
      fetch(api.downloadVersionUrl(itemId, leftVersion), {
        headers: { Authorization: `Bearer ${localStorage.getItem("devbox_token") || ""}` },
      }).then((res) => {
        if (!res.ok) throw new Error("Failed to load left version");
        return res.text();
      }),
      fetch(api.downloadVersionUrl(itemId, rightVersion), {
        headers: { Authorization: `Bearer ${localStorage.getItem("devbox_token") || ""}` },
      }).then((res) => {
        if (!res.ok) throw new Error("Failed to load right version");
        return res.text();
      }),
    ])
      .then(([left, right]) => {
        setLeftContent(left);
        setRightContent(right);
      })
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, [itemId, leftVersion, rightVersion]);

  if (versions.length < 2) {
    return (
      <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
        <div className="rounded-xl bg-white p-6 dark:bg-zinc-900">
          Need at least two versions to diff.
          <button onClick={onClose} className="ml-4 text-blue-600">Close</button>
        </div>
      </div>
    );
  }

  return (
    <div className="fixed inset-0 z-50 flex flex-col bg-black/50 p-4">
      <div className="flex flex-1 flex-col rounded-xl border border-zinc-200 bg-white dark:border-zinc-800 dark:bg-zinc-900">
        <div className="flex items-center justify-between border-b border-zinc-200 px-4 py-3 dark:border-zinc-800">
          <div className="flex items-center gap-4">
            <h2 className="text-lg font-semibold">Diff</h2>
            <select
              value={leftVersion}
              onChange={(e) => setLeftVersion(e.target.value)}
              className="rounded border border-zinc-300 px-2 py-1 text-sm dark:border-zinc-700 dark:bg-zinc-800"
            >
              {versions.map((v) => (
                <option key={v.id} value={v.id}>
                  Version {v.version}
                </option>
              ))}
            </select>
            <span className="text-zinc-500">→</span>
            <select
              value={rightVersion}
              onChange={(e) => setRightVersion(e.target.value)}
              className="rounded border border-zinc-300 px-2 py-1 text-sm dark:border-zinc-700 dark:bg-zinc-800"
            >
              {versions.map((v) => (
                <option key={v.id} value={v.id}>
                  Version {v.version}
                </option>
              ))}
            </select>
          </div>
          <button
            onClick={onClose}
            className="rounded-lg px-3 py-1 text-sm hover:bg-zinc-100 dark:hover:bg-zinc-800"
          >
            Close
          </button>
        </div>

        {error && (
          <div className="m-4 rounded-lg bg-red-50 px-4 py-2 text-sm text-red-600 dark:bg-red-950 dark:text-red-400">
            {error}
          </div>
        )}

        {loading ? (
          <div className="flex flex-1 items-center justify-center">Loading versions...</div>
        ) : (
          <div className="flex-1 overflow-hidden">
            <DiffEditor
              height="100%"
              original={leftContent}
              modified={rightContent}
              theme="vs-dark"
              options={{
                renderSideBySide: true,
                minimap: { enabled: false },
                automaticLayout: true,
                readOnly: true,
              }}
            />
          </div>
        )}
      </div>
    </div>
  );
}
