"use client";

import { useEffect, useState } from "react";
import { api, FileItem, ShareLink } from "@/lib/api";

interface Props {
  item: FileItem;
  onClose: () => void;
}

export default function ShareDialog({ item, onClose }: Props) {
  const [links, setLinks] = useState<ShareLink[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    api
      .listShareLinks(item.id)
      .then(setLinks)
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, [item.id]);

  const createLink = async () => {
    try {
      const link = await api.createShareLink(item.id, "read");
      setLinks((prev) => [link, ...prev]);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Failed to create link");
    }
  };

  const deleteLink = async (linkId: string) => {
    try {
      await api.deleteShareLink(linkId);
      setLinks((prev) => prev.filter((l) => l.id !== linkId));
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Failed to delete link");
    }
  };

  const copyToClipboard = (url: string) => {
    navigator.clipboard.writeText(url);
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
      <div className="w-full max-w-md rounded-xl border border-zinc-200 bg-white p-6 shadow-lg dark:border-zinc-800 dark:bg-zinc-900">
        <div className="mb-4 flex items-center justify-between">
          <h2 className="text-lg font-semibold">Share {item.name}</h2>
          <button onClick={onClose} className="text-sm hover:underline">
            Close
          </button>
        </div>

        {error && (
          <div className="mb-4 rounded-lg bg-red-50 px-4 py-2 text-sm text-red-600 dark:bg-red-950 dark:text-red-400">
            {error}
          </div>
        )}

        <button
          onClick={createLink}
          className="mb-4 w-full rounded-lg bg-foreground py-2 text-sm font-medium text-background"
        >
          Create read-only link
        </button>

        {loading ? (
          <div className="py-4 text-center text-sm text-zinc-500">Loading...</div>
        ) : links.length === 0 ? (
          <div className="py-4 text-center text-sm text-zinc-500">No share links yet.</div>
        ) : (
          <div className="flex flex-col gap-2">
            {links.map((link) => {
              const url = `${window.location.origin}/share/${link.token}`;
              return (
                <div
                  key={link.id}
                  className="flex items-center justify-between rounded-lg border border-zinc-200 p-3 dark:border-zinc-800"
                >
                  <div className="min-w-0 flex-1">
                    <div className="truncate text-sm font-medium">{url}</div>
                    <div className="text-xs text-zinc-500">
                      {link.permission} · {new Date(link.created_at).toLocaleDateString()}
                    </div>
                  </div>
                  <div className="ml-2 flex gap-2">
                    <button
                      onClick={() => copyToClipboard(url)}
                      className="text-xs text-blue-600 hover:underline dark:text-blue-400"
                    >
                      Copy
                    </button>
                    <button
                      onClick={() => deleteLink(link.id)}
                      className="text-xs text-red-600 hover:underline dark:text-red-400"
                    >
                      Delete
                    </button>
                  </div>
                </div>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
}
