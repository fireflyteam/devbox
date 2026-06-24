const API_URL = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

export interface User {
  id: string;
  email: string;
  name: string;
  created_at: string;
}

export interface Workspace {
  id: string;
  organization_id: string;
  name: string;
  created_at: string;
}

export interface FileItem {
  id: string;
  type: "folder" | "file";
  name: string;
  path: string;
  size: number;
  mime_type: string;
  checksum: string;
  version_count: number;
  created_at: string;
  updated_at: string;
}

export interface FileVersion {
  id: string;
  file_item_id: string;
  version: number;
  size: number;
  checksum: string;
  merge_base_version_id?: string;
  merge_local_version_id?: string;
  merge_remote_version_id?: string;
  created_at: string;
}

export interface MergeRequest {
  base_version_id: string;
  local_version_id: string;
  remote_version_id: string;
  resolved_content?: string;
}

export interface MergeResponse {
  version: number;
  has_conflict: boolean;
  content?: string;
  preview_only: boolean;
}

export interface Comment {
  id: string;
  file_item_id: string;
  version_id?: string;
  author_id: string;
  author?: {
    id: string;
    email: string;
    name: string;
  };
  content: string;
  line_start?: number;
  line_end?: number;
  status: "open" | "resolved";
  created_at: string;
  updated_at: string;
}

export interface ShareLink {
  id: string;
  file_item_id: string;
  token: string;
  permission: string;
  expires_at?: string;
  created_at: string;
}

export interface Membership {
  id: string;
  user_id: string;
  organization_id: string;
  role: string;
  user: User;
}

export interface AuthResponse {
  access_token: string;
  user: User;
}

function getToken(): string | null {
  if (typeof window === "undefined") return null;
  return localStorage.getItem("devbox_token");
}

async function request<T>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const token = getToken();
  const headers: Record<string, string> = {
    ...(options.headers as Record<string, string>),
  };

  // Only set JSON content type for non-FormData bodies.
  if (!(options.body instanceof FormData)) {
    headers["Content-Type"] = headers["Content-Type"] || "application/json";
  }

  if (token) {
    headers["Authorization"] = `Bearer ${token}`;
  }

  const res = await fetch(`${API_URL}${path}`, {
    ...options,
    headers,
  });

  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: "Request failed" }));
    throw new Error(err.error || `HTTP ${res.status}`);
  }

  return res.json() as Promise<T>;
}

export const api = {
  register: (email: string, password: string, name: string) =>
    request<AuthResponse>("/api/auth/register", {
      method: "POST",
      body: JSON.stringify({ email, password, name }),
    }),

  login: (email: string, password: string) =>
    request<AuthResponse>("/api/auth/login", {
      method: "POST",
      body: JSON.stringify({ email, password }),
    }),

  me: () => request<User>("/api/me"),

  listWorkspaces: () => request<Workspace[]>("/api/workspaces"),

  getItem: (itemId: string) => request<FileItem>(`/api/items/${itemId}`),

  createWorkspace: (name: string) =>
    request<Workspace>("/api/workspaces", {
      method: "POST",
      body: JSON.stringify({ name }),
    }),

  listItems: (workspaceId: string, parentId?: string) =>
    request<FileItem[]>(
      `/api/workspaces/${workspaceId}/items${
        parentId ? `?parent_id=${parentId}` : ""
      }`
    ),

  createFolder: (workspaceId: string, name: string, parentId?: string) =>
    request<FileItem>(`/api/workspaces/${workspaceId}/items`, {
      method: "POST",
      body: JSON.stringify({ name, parent_id: parentId }),
    }),

  uploadFile: (workspaceId: string, file: File, parentId?: string) => {
    const form = new FormData();
    form.append("file", file);
    if (parentId) form.append("parent_id", parentId);

    return request<FileItem>(`/api/workspaces/${workspaceId}/upload`, {
      method: "POST",
      body: form,
      headers: {},
    });
  },

  downloadUrl: (itemId: string) => `${API_URL}/api/items/${itemId}/download`,

  listVersions: (itemId: string) =>
    request<FileVersion[]>(`/api/items/${itemId}/versions`),

  downloadVersionUrl: (itemId: string, versionId: string) =>
    `${API_URL}/api/items/${itemId}/versions/${versionId}/download`,

  restoreVersion: (itemId: string, versionId: string) =>
    request<FileVersion>(
      `/api/items/${itemId}/versions/${versionId}/restore`,
      { method: "POST" }
    ),

  getFileContent: (itemId: string) =>
    fetch(`${API_URL}/api/items/${itemId}/content`, {
      headers: { Authorization: `Bearer ${getToken() || ""}` },
    }).then((res) => {
      if (!res.ok) throw new Error("Failed to load file content");
      return res.text();
    }),

  updateFileContent: (itemId: string, content: string) =>
    fetch(`${API_URL}/api/items/${itemId}/content`, {
      method: "PUT",
      headers: {
        "Content-Type": "text/plain",
        Authorization: `Bearer ${getToken() || ""}`,
      },
      body: content,
    }).then((res) => {
      if (!res.ok) throw new Error("Failed to save file");
      return res.json() as Promise<FileItem>;
    }),

  listComments: (itemId: string) => request<Comment[]>(`/api/items/${itemId}/comments`),

  createComment: (itemId: string, data: Partial<Comment>) =>
    request<Comment>(`/api/items/${itemId}/comments`, {
      method: "POST",
      body: JSON.stringify(data),
    }),

  updateComment: (commentId: string, data: Partial<Comment>) =>
    request<Comment>(`/api/comments/${commentId}`, {
      method: "PATCH",
      body: JSON.stringify(data),
    }),

  deleteComment: (commentId: string) =>
    request<void>(`/api/comments/${commentId}`, { method: "DELETE" }),

  eventsUrl: () => `${API_URL}/api/events`,

  wsUrl: () => `${API_URL.replace(/^http/, "ws")}/api/ws`,

  listShareLinks: (itemId: string) => request<ShareLink[]>(`/api/items/${itemId}/shares`),

  createShareLink: (itemId: string, permission: string = "read") =>
    request<ShareLink>(`/api/items/${itemId}/shares`, {
      method: "POST",
      body: JSON.stringify({ permission }),
    }),

  deleteShareLink: (linkId: string) =>
    request<void>(`/api/shares/${linkId}`, { method: "DELETE" }),

  listMembers: (orgId: string) => request<Membership[]>(`/api/organizations/${orgId}/members`),

  inviteMember: (orgId: string, email: string, role: string) =>
    request<Membership>(`/api/organizations/${orgId}/members`, {
      method: "POST",
      body: JSON.stringify({ email, role }),
    }),

  removeMember: (orgId: string, userId: string) =>
    request<void>(`/api/organizations/${orgId}/members/${userId}`, {
      method: "DELETE",
    }),

  previewMerge: (itemId: string, data: Omit<MergeRequest, "resolved_content">) =>
    request<MergeResponse>(`/api/items/${itemId}/merge`, {
      method: "POST",
      body: JSON.stringify(data),
    }),

  submitMerge: (itemId: string, data: MergeRequest) =>
    request<MergeResponse>(`/api/items/${itemId}/merge`, {
      method: "POST",
      body: JSON.stringify(data),
    }),
};
