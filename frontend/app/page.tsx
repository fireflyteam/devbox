"use client";

import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/components/AuthProvider";
import { api, FileItem, Workspace } from "@/lib/api";
import VersionHistory from "@/components/VersionHistory";
import MemberManagement from "@/components/MemberManagement";

export default function HomePage() {
  const { user, logout } = useAuth();
  const [workspaces, setWorkspaces] = useState<Workspace[]>([]);
  const [currentWorkspace, setCurrentWorkspace] = useState<Workspace | null>(null);
  const [items, setItems] = useState<FileItem[]>([]);
  const [parentId, setParentId] = useState<string | undefined>(undefined);
  const [breadcrumbs, setBreadcrumbs] = useState<FileItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [newFolderName, setNewFolderName] = useState("");
  const [historyItem, setHistoryItem] = useState<FileItem | null>(null);
  const [showMembers, setShowMembers] = useState(false);
  const router = useRouter();

  useEffect(() => {
    api
      .listWorkspaces()
      .then((ws) => {
        setWorkspaces(ws);
        if (ws.length > 0) {
          setCurrentWorkspace(ws[0]);
        }
      })
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, []);

  useEffect(() => {
    if (!currentWorkspace) return;
    loadItems(currentWorkspace.id, parentId);
  }, [currentWorkspace, parentId]);

  const loadItems = (workspaceId: string, pid?: string) => {
    api
      .listItems(workspaceId, pid)
      .then(setItems)
      .catch((err) => setError(err.message));
  };

  const handleCreateFolder = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!currentWorkspace || !newFolderName) return;
    try {
      await api.createFolder(currentWorkspace.id, newFolderName, parentId);
      setNewFolderName("");
      loadItems(currentWorkspace.id, parentId);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Failed to create folder");
    }
  };

  const handleUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
    if (!currentWorkspace || !e.target.files?.[0]) return;
    try {
      await api.uploadFile(currentWorkspace.id, e.target.files[0], parentId);
      loadItems(currentWorkspace.id, parentId);
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Failed to upload file");
    }
  };

  const openFolder = (folder: FileItem) => {
    setParentId(folder.id);
    setBreadcrumbs((prev) => [...prev, folder]);
  };

  const navigateToBreadcrumb = (index: number) => {
    const newCrumbs = breadcrumbs.slice(0, index + 1);
    setBreadcrumbs(newCrumbs);
    setParentId(newCrumbs.length > 0 ? newCrumbs[newCrumbs.length - 1].id : undefined);
  };

  if (loading) {
    return (
      <div className="flex flex-1 items-center justify-center">
        Loading...
      </div>
    );
  }

  return (
    <div className="flex flex-1 flex-col">
      <header className="flex items-center justify-between border-b border-zinc-200 px-6 py-4 dark:border-zinc-800">
        <div className="flex items-center gap-4">
          <h1 className="text-xl font-semibold">DevBox</h1>
          {workspaces.length > 1 && (
            <select
              value={currentWorkspace?.id || ""}
              onChange={(e) =>
                setCurrentWorkspace(workspaces.find((w) => w.id === e.target.value) || null)
              }
              className="rounded border border-zinc-300 px-2 py-1 text-sm dark:border-zinc-700 dark:bg-zinc-800"
            >
              {workspaces.map((ws) => (
                <option key={ws.id} value={ws.id}>
                  {ws.name}
                </option>
              ))}
            </select>
          )}
          {currentWorkspace && (
            <button
              onClick={() => setShowMembers(true)}
              className="rounded-lg border border-zinc-300 px-3 py-1 text-sm hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
            >
              Members
            </button>
          )}
        </div>
        <div className="flex items-center gap-4">
          <span className="text-sm text-zinc-600 dark:text-zinc-400">{user?.email}</span>
          <button
            onClick={logout}
            className="rounded-lg border border-zinc-300 px-3 py-1 text-sm hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800"
          >
            Sign out
          </button>
        </div>
      </header>

      <main className="flex flex-1 flex-col p-6">
        {error && (
          <div className="mb-4 rounded-lg bg-red-50 px-4 py-2 text-sm text-red-600 dark:bg-red-950 dark:text-red-400">
            {error}
          </div>
        )}

        <div className="mb-4 flex items-center gap-2 text-sm text-zinc-600 dark:text-zinc-400">
          <button onClick={() => { setParentId(undefined); setBreadcrumbs([]); }} className="hover:underline">
            Root
          </button>
          {breadcrumbs.map((crumb, idx) => (
            <span key={crumb.id} className="flex items-center gap-2">
              <span>/</span>
              <button onClick={() => navigateToBreadcrumb(idx)} className="hover:underline">
                {crumb.name}
              </button>
            </span>
          ))}
        </div>

        <div className="mb-6 flex flex-wrap items-center gap-3">
          <form onSubmit={handleCreateFolder} className="flex gap-2">
            <input
              type="text"
              placeholder="New folder name"
              value={newFolderName}
              onChange={(e) => setNewFolderName(e.target.value)}
              className="rounded-lg border border-zinc-300 px-3 py-1 text-sm dark:border-zinc-700 dark:bg-zinc-800"
            />
            <button
              type="submit"
              className="rounded-lg bg-foreground px-3 py-1 text-sm font-medium text-background"
            >
              Create folder
            </button>
          </form>
          <label className="cursor-pointer rounded-lg border border-zinc-300 px-3 py-1 text-sm font-medium hover:bg-zinc-100 dark:border-zinc-700 dark:hover:bg-zinc-800">
            Upload file
            <input type="file" className="hidden" onChange={handleUpload} />
          </label>
        </div>

        <div className="rounded-xl border border-zinc-200 dark:border-zinc-800">
          <div className="grid grid-cols-12 gap-4 border-b border-zinc-200 px-4 py-2 text-sm font-medium text-zinc-600 dark:border-zinc-800 dark:text-zinc-400">
            <div className="col-span-6">Name</div>
            <div className="col-span-3">Type</div>
            <div className="col-span-3">Size</div>
          </div>
          {items.length === 0 && (
            <div className="px-4 py-8 text-center text-zinc-500">This folder is empty.</div>
          )}
          {items.map((item) => (
            <div
              key={item.id}
              className="grid grid-cols-12 gap-4 border-b border-zinc-100 px-4 py-3 text-sm last:border-0 hover:bg-zinc-50 dark:border-zinc-900 dark:hover:bg-zinc-900/50"
            >
              <div className="col-span-6 flex items-center gap-2">
                {item.type === "folder" ? (
                  <button
                    onClick={() => openFolder(item)}
                    className="font-medium text-blue-600 hover:underline dark:text-blue-400"
                  >
                    {item.name}
                  </button>
                ) : (
                  <button
                    onClick={() => router.push(`/file/${item.id}`)}
                    className="font-medium hover:underline text-left"
                  >
                    {item.name}
                  </button>
                )}
                {item.type === "file" && item.version_count > 1 && (
                  <button
                    onClick={() => setHistoryItem(item)}
                    className="ml-2 text-xs text-zinc-500 hover:text-zinc-800 dark:hover:text-zinc-300"
                  >
                    ({item.version_count} versions)
                  </button>
                )}
              </div>
              <div className="col-span-3 capitalize">{item.type}</div>
              <div className="col-span-3">{item.type === "file" ? formatBytes(item.size) : "—"}</div>
            </div>
          ))}
        </div>
      </main>

      {historyItem && (
        <VersionHistory
          itemId={historyItem.id}
          itemName={historyItem.name}
          onClose={() => setHistoryItem(null)}
          onRestore={() => {
            if (currentWorkspace) {
              loadItems(currentWorkspace.id, parentId);
            }
            setHistoryItem(null);
          }}
        />
      )}

      {showMembers && currentWorkspace && (
        <MemberManagement
          organizationId={currentWorkspace.organization_id}
          onClose={() => setShowMembers(false)}
        />
      )}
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
