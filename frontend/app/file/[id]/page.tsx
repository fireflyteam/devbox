"use client";

import { useEffect, useState } from "react";
import { useParams, useRouter } from "next/navigation";
import { useAuth } from "@/components/AuthProvider";
import { api, FileItem } from "@/lib/api";
import FileEditor from "@/components/FileEditor";
import VersionHistory from "@/components/VersionHistory";
import DiffViewer from "@/components/DiffViewer";
import CommentsPanel from "@/components/CommentsPanel";
import ShareDialog from "@/components/ShareDialog";
import MergeView from "@/components/MergeView";
import { FileVersion } from "@/lib/api";

export default function FilePage() {
  const { id } = useParams<{ id: string }>();
  const router = useRouter();
  const { user } = useAuth();
  const [item, setItem] = useState<FileItem | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [showHistory, setShowHistory] = useState(false);
  const [showDiff, setShowDiff] = useState(false);
  const [showShare, setShowShare] = useState(false);
  const [showMerge, setShowMerge] = useState(false);
  const [mergeVersions, setMergeVersions] = useState<{ base: FileVersion; local: FileVersion; remote: FileVersion } | null>(null);
  const [versions, setVersions] = useState<any[]>([]);
  const [selectedLine, setSelectedLine] = useState<number | undefined>(undefined);
  const [commentsKey, setCommentsKey] = useState(0);

  useEffect(() => {
    api
      .getItem(id)
      .then(setItem)
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));

    api
      .listVersions(id)
      .then(setVersions)
      .catch((err) => console.error("Failed to load versions", err));
  }, [id]);

  useEffect(() => {
    const token = localStorage.getItem("devbox_token");
    if (!token) return;

    const source = new EventSource(`${api.eventsUrl()}?token=${token}`);
    source.onmessage = (event) => {
      try {
        const data = JSON.parse(event.data);
        if (data.type === "file.changed" && data.file_id === id) {
          api.getItem(id).then(setItem);
          api.listVersions(id).then(setVersions);
        }
        if (data.type?.startsWith("comment.")) {
          setCommentsKey((k) => k + 1);
        }
      } catch {
        // ignore
      }
    };

    const ws = new WebSocket(`${api.wsUrl()}?token=${token}`);
    ws.onopen = () => {
      ws.send(JSON.stringify({ type: "join", room: `file:${id}` }));
    };
    ws.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data);
        if (msg.type === "comment.created" || msg.type === "comment.updated") {
          setCommentsKey((k) => k + 1);
        }
        if (msg.type === "presence") {
          // Could show toast/indicator in the future.
        }
      } catch {
        // ignore
      }
    };

    return () => {
      source.close();
      ws.close();
    };
  }, [id]);

  if (loading) {
    return (
      <div className="flex flex-1 items-center justify-center">
        Loading file...
      </div>
    );
  }

  if (error || !item) {
    return (
      <div className="flex flex-1 flex-col items-center justify-center gap-4">
        <div className="text-red-600">{error || "File not found"}</div>
        <button
          onClick={() => router.push("/")}
          className="rounded-lg bg-foreground px-4 py-2 text-background"
        >
          Back to files
        </button>
      </div>
    );
  }

  return (
    <div className="flex flex-1 flex-col">
      <header className="flex items-center justify-between border-b border-zinc-200 px-6 py-3 dark:border-zinc-800">
        <div className="flex items-center gap-4">
          <button
            onClick={() => router.push("/")}
            className="text-sm text-zinc-600 hover:underline dark:text-zinc-400"
          >
            ← Back
          </button>
          <h1 className="text-lg font-semibold">{item.name}</h1>
        </div>
        <div className="flex items-center gap-3">
          <button
            onClick={() => setShowHistory(true)}
            className="rounded-lg border border-zinc-300 px-3 py-1.5 text-sm hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
          >
            Versions ({item.version_count})
          </button>
          {versions.length > 1 && (
            <button
              onClick={() => setShowDiff(true)}
              className="rounded-lg border border-zinc-300 px-3 py-1.5 text-sm hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
            >
              Diff
            </button>
          )}
          <button
            onClick={() => setShowShare(true)}
            className="rounded-lg border border-zinc-300 px-3 py-1.5 text-sm hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
          >
            Share
          </button>
          <span className="text-sm text-zinc-600 dark:text-zinc-400">{user?.email}</span>
        </div>
      </header>

      <div className="flex flex-1 overflow-hidden">
        <div className="flex flex-1 flex-col">
          <FileEditor
            item={item}
            onSaved={(updated) => {
              setItem(updated);
              api.listVersions(id).then(setVersions);
            }}
            selectedLine={selectedLine}
            onLineSelect={setSelectedLine}
          />
        </div>
        <CommentsPanel
          key={commentsKey}
          itemId={item.id}
          selectedLine={selectedLine}
          onSelectLine={setSelectedLine}
        />
      </div>

      {showHistory && (
        <VersionHistory
          itemId={item.id}
          itemName={item.name}
          onClose={() => setShowHistory(false)}
          onRestore={(updated) => {
            if (updated) setItem(updated);
            api.listVersions(id).then(setVersions);
          }}
          onMerge={(base, local, remote) => {
            setMergeVersions({ base, local, remote });
            setShowHistory(false);
            setShowMerge(true);
          }}
        />
      )}

      {showMerge && mergeVersions && item && (
        <div className="fixed inset-0 z-50 flex flex-col bg-white dark:bg-zinc-950">
          <MergeView
            item={item}
            baseVersion={mergeVersions.base}
            localVersion={mergeVersions.local}
            remoteVersion={mergeVersions.remote}
            onDone={() => {
              setShowMerge(false);
              setMergeVersions(null);
              api.getItem(id).then(setItem);
              api.listVersions(id).then(setVersions);
            }}
          />
        </div>
      )}

      {showDiff && <DiffViewer itemId={item.id} versions={versions} onClose={() => setShowDiff(false)} />}

      {showShare && item && <ShareDialog item={item} onClose={() => setShowShare(false)} />}
    </div>
  );
}
