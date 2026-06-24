"use client";

import { useEffect, useState } from "react";
import { api, FileVersion } from "@/lib/api";

interface Props {
  itemId: string;
  itemName: string;
  onClose: () => void;
  onRestore?: (item?: any) => void;
  onMerge?: (base: FileVersion, local: FileVersion, remote: FileVersion) => void;
}

export default function VersionHistory({ itemId, itemName, onClose, onRestore, onMerge }: Props) {
  const [versions, setVersions] = useState<FileVersion[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [mergeMode, setMergeMode] = useState(false);
  const [baseId, setBaseId] = useState<string>("");
  const [localId, setLocalId] = useState<string>("");
  const [remoteId, setRemoteId] = useState<string>("");

  useEffect(() => {
    api
      .listVersions(itemId)
      .then(setVersions)
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, [itemId]);

  const handleRestore = async (versionId: string) => {
    try {
      await api.restoreVersion(itemId, versionId);
      const updated = await api.listVersions(itemId);
      setVersions(updated);
      onRestore?.();
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Restore failed");
    }
  };

  const handleMerge = () => {
    const base = versions.find((v) => v.id === baseId);
    const local = versions.find((v) => v.id === localId);
    const remote = versions.find((v) => v.id === remoteId);
    if (base && local && remote) {
      onMerge?.(base, local, remote);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
      <div className="w-full max-w-3xl rounded-xl border border-zinc-200 bg-white p-6 shadow-lg dark:border-zinc-800 dark:bg-zinc-900">
        <div className="mb-4 flex items-center justify-between">
          <h2 className="text-lg font-semibold">Version History: {itemName}</h2>
          <button
            onClick={onClose}
            className="rounded-lg px-3 py-1 text-sm hover:bg-zinc-100 dark:hover:bg-zinc-800"
          >
            Close
          </button>
        </div>

        {error && (
          <div className="mb-4 rounded-lg bg-red-50 px-4 py-2 text-sm text-red-600 dark:bg-red-950 dark:text-red-400">
            {error}
          </div>
        )}

        <div className="mb-4 flex items-center justify-between">
          <button
            onClick={() => setMergeMode((m) => !m)}
            className="rounded-lg border border-zinc-300 px-3 py-1.5 text-sm hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
          >
            {mergeMode ? "Cancel Merge" : "Select Versions to Merge"}
          </button>
          {mergeMode && (
            <button
              onClick={handleMerge}
              disabled={!baseId || !localId || !remoteId}
              className="rounded-lg bg-foreground px-4 py-1.5 text-sm font-medium text-background disabled:opacity-50"
            >
              Start Merge
            </button>
          )}
        </div>

        {loading ? (
          <div className="py-8 text-center">Loading versions...</div>
        ) : versions.length === 0 ? (
          <div className="py-8 text-center text-zinc-500">No versions found.</div>
        ) : (
          <div className="max-h-96 overflow-auto rounded-lg border border-zinc-200 dark:border-zinc-800">
            <table className="w-full text-sm">
              <thead className="bg-zinc-50 dark:bg-zinc-800">
                <tr>
                  {mergeMode && (
                    <>
                      <th className="px-2 py-2 text-center">Base</th>
                      <th className="px-2 py-2 text-center">Local</th>
                      <th className="px-2 py-2 text-center">Remote</th>
                    </>
                  )}
                  <th className="px-4 py-2 text-left">Version</th>
                  <th className="px-4 py-2 text-left">Size</th>
                  <th className="px-4 py-2 text-left">Created</th>
                  <th className="px-4 py-2 text-right">Actions</th>
                </tr>
              </thead>
              <tbody>
                {versions.map((v) => (
                  <tr
                    key={v.id}
                    className="border-t border-zinc-100 dark:border-zinc-800"
                  >
                    {mergeMode && (
                      <>
                        <td className="px-2 py-3 text-center">
                          <input
                            type="radio"
                            name="merge-base"
                            checked={baseId === v.id}
                            onChange={() => setBaseId(v.id)}
                          />
                        </td>
                        <td className="px-2 py-3 text-center">
                          <input
                            type="radio"
                            name="merge-local"
                            checked={localId === v.id}
                            onChange={() => setLocalId(v.id)}
                          />
                        </td>
                        <td className="px-2 py-3 text-center">
                          <input
                            type="radio"
                            name="merge-remote"
                            checked={remoteId === v.id}
                            onChange={() => setRemoteId(v.id)}
                          />
                        </td>
                      </>
                    )}
                    <td className="px-4 py-3">{v.version}</td>
                    <td className="px-4 py-3">{formatBytes(v.size)}</td>
                    <td className="px-4 py-3">{new Date(v.created_at).toLocaleString()}</td>
                    <td className="px-4 py-3 text-right">
                      <a
                        href={api.downloadVersionUrl(itemId, v.id)}
                        target="_blank"
                        rel="noreferrer"
                        className="mr-3 text-blue-600 hover:underline dark:text-blue-400"
                      >
                        Download
                      </a>
                      <button
                        onClick={() => handleRestore(v.id)}
                        className="text-blue-600 hover:underline dark:text-blue-400"
                      >
                        Restore
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  );
}

function formatBytes(bytes: number): string {
  if (bytes === 0) return "0 B";
  const k = 1024;
  const sizes = ["B", "KB", "MB", "GB"];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + " " + sizes[i];
}
