"use client";

import { useEffect, useState } from "react";
import { api, Membership } from "@/lib/api";

interface Props {
  organizationId: string;
  onClose: () => void;
}

export default function MemberManagement({ organizationId, onClose }: Props) {
  const [members, setMembers] = useState<Membership[]>([]);
  const [email, setEmail] = useState("");
  const [role, setRole] = useState("editor");
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  const load = () => {
    api
      .listMembers(organizationId)
      .then(setMembers)
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    load();
  }, [organizationId]);

  const invite = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await api.inviteMember(organizationId, email, role);
      setEmail("");
      load();
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Invite failed");
    }
  };

  const remove = async (userId: string) => {
    try {
      await api.removeMember(organizationId, userId);
      load();
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Remove failed");
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
      <div className="w-full max-w-md rounded-xl border border-zinc-200 bg-white p-6 shadow-lg dark:border-zinc-800 dark:bg-zinc-900">
        <div className="mb-4 flex items-center justify-between">
          <h2 className="text-lg font-semibold">Members</h2>
          <button onClick={onClose} className="text-sm hover:underline">
            Close
          </button>
        </div>

        {error && (
          <div className="mb-4 rounded-lg bg-red-50 px-4 py-2 text-sm text-red-600 dark:bg-red-950 dark:text-red-400">
            {error}
          </div>
        )}

        <form onSubmit={invite} className="mb-4 flex gap-2">
          <input
            type="email"
            placeholder="Email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            className="flex-1 rounded-lg border border-zinc-300 px-3 py-1.5 text-sm dark:border-zinc-700 dark:bg-zinc-800"
          />
          <select
            value={role}
            onChange={(e) => setRole(e.target.value)}
            className="rounded-lg border border-zinc-300 px-2 py-1.5 text-sm dark:border-zinc-700 dark:bg-zinc-800"
          >
            <option value="viewer">Viewer</option>
            <option value="editor">Editor</option>
            <option value="admin">Admin</option>
          </select>
          <button
            type="submit"
            className="rounded-lg bg-foreground px-3 py-1.5 text-sm font-medium text-background"
          >
            Invite
          </button>
        </form>

        {loading ? (
          <div className="py-4 text-center text-sm text-zinc-500">Loading...</div>
        ) : (
          <div className="flex flex-col gap-2">
            {members.map((m) => (
              <div
                key={m.id}
                className="flex items-center justify-between rounded-lg border border-zinc-200 p-3 dark:border-zinc-800"
              >
                <div>
                  <div className="text-sm font-medium">{m.user.email}</div>
                  <div className="text-xs capitalize text-zinc-500">{m.role}</div>
                </div>
                <button
                  onClick={() => remove(m.user_id)}
                  className="text-xs text-red-600 hover:underline dark:text-red-400"
                >
                  Remove
                </button>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
