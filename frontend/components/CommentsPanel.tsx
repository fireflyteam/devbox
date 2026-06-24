"use client";

import { useEffect, useState } from "react";
import { api, Comment } from "@/lib/api";

interface Props {
  itemId: string;
  selectedLine?: number;
  onSelectLine?: (line: number) => void;
}

export default function CommentsPanel({ itemId, selectedLine, onSelectLine }: Props) {
  const [comments, setComments] = useState<Comment[]>([]);
  const [loading, setLoading] = useState(true);
  const [newComment, setNewComment] = useState("");
  const [error, setError] = useState("");

  const load = () => {
    api
      .listComments(itemId)
      .then(setComments)
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  };

  useEffect(() => {
    load();
  }, [itemId]);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newComment.trim()) return;
    try {
      await api.createComment(itemId, {
        content: newComment,
        line_start: selectedLine,
        line_end: selectedLine,
      });
      setNewComment("");
      load();
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Failed to add comment");
    }
  };

  const toggleStatus = async (comment: Comment) => {
    try {
      await api.updateComment(comment.id, {
        status: comment.status === "open" ? "resolved" : "open",
      });
      load();
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Failed to update comment");
    }
  };

  const handleDelete = async (commentId: string) => {
    try {
      await api.deleteComment(commentId);
      load();
    } catch (err: unknown) {
      setError(err instanceof Error ? err.message : "Failed to delete comment");
    }
  };

  return (
    <div className="flex h-full w-80 flex-col border-l border-zinc-200 bg-zinc-50 dark:border-zinc-800 dark:bg-zinc-950">
      <div className="border-b border-zinc-200 px-4 py-3 font-semibold dark:border-zinc-800">
        Comments
      </div>

      {error && (
        <div className="m-2 rounded-lg bg-red-50 px-3 py-2 text-xs text-red-600 dark:bg-red-950 dark:text-red-400">
          {error}
        </div>
      )}

      <div className="flex-1 overflow-auto p-4">
        {loading ? (
          <div className="text-sm text-zinc-500">Loading comments...</div>
        ) : comments.length === 0 ? (
          <div className="text-sm text-zinc-500">No comments yet.</div>
        ) : (
          <div className="flex flex-col gap-3">
            {comments.map((comment) => (
              <div
                key={comment.id}
                className={`rounded-lg border p-3 text-sm ${
                  comment.status === "resolved"
                    ? "border-zinc-200 bg-zinc-100 opacity-70 dark:border-zinc-800 dark:bg-zinc-900"
                    : "border-zinc-300 bg-white dark:border-zinc-700 dark:bg-zinc-900"
                }`}
              >
                <div className="mb-1 flex items-center justify-between">
                  <span className="text-xs font-medium text-zinc-600 dark:text-zinc-400">
                    {comment.author?.name || comment.author?.email || "Unknown"}
                  </span>
                  {comment.line_start && (
                    <button
                      onClick={() => onSelectLine?.(comment.line_start!)}
                      className="text-xs text-blue-600 hover:underline dark:text-blue-400"
                    >
                      line {comment.line_start}
                    </button>
                  )}
                </div>
                <p className="whitespace-pre-wrap text-zinc-800 dark:text-zinc-200">
                  {comment.content}
                </p>
                <div className="mt-2 flex items-center gap-2">
                  <button
                    onClick={() => toggleStatus(comment)}
                    className="text-xs text-blue-600 hover:underline dark:text-blue-400"
                  >
                    {comment.status === "open" ? "Resolve" : "Reopen"}
                  </button>
                  <button
                    onClick={() => handleDelete(comment.id)}
                    className="text-xs text-red-600 hover:underline dark:text-red-400"
                  >
                    Delete
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>

      <form onSubmit={handleSubmit} className="border-t border-zinc-200 p-3 dark:border-zinc-800">
        {selectedLine && (
          <div className="mb-2 text-xs text-zinc-500">
            Commenting on line {selectedLine}{" "}
            <button
              type="button"
              onClick={() => onSelectLine?.(0)}
              className="text-blue-600 hover:underline dark:text-blue-400"
            >
              (clear)
            </button>
          </div>
        )}
        <textarea
          value={newComment}
          onChange={(e) => setNewComment(e.target.value)}
          placeholder="Add a comment..."
          className="mb-2 h-20 w-full rounded-lg border border-zinc-300 p-2 text-sm dark:border-zinc-700 dark:bg-zinc-800"
        />
        <button
          type="submit"
          disabled={!newComment.trim()}
          className="w-full rounded-lg bg-foreground py-1.5 text-sm font-medium text-background disabled:opacity-50"
        >
          Comment
        </button>
      </form>
    </div>
  );
}
