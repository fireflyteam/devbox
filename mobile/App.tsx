import { StatusBar } from 'expo-status-bar';
import { useEffect, useState } from 'react';
import {
  StyleSheet,
  Text,
  View,
  TextInput,
  Button,
  FlatList,
  TouchableOpacity,
  ActivityIndicator,
} from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

interface User {
  id: string;
  email: string;
  name: string;
}

interface Workspace {
  id: string;
  name: string;
}

interface FileItem {
  id: string;
  type: 'folder' | 'file';
  name: string;
  path: string;
  size: number;
}

interface Comment {
  id: string;
  content: string;
  author?: { email: string; name: string };
  line_start?: number;
  status: string;
}

async function request<T>(apiUrl: string, path: string, options: RequestInit = {}, token?: string): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string>),
  };
  if (token) headers['Authorization'] = `Bearer ${token}`;

  const res = await fetch(`${apiUrl}${path}`, { ...options, headers });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: 'Request failed' }));
    throw new Error(err.error || `HTTP ${res.status}`);
  }
  return res.json() as Promise<T>;
}

export default function App() {
  const [serverUrl, setServerUrl] = useState('http://localhost:8080');
  const [token, setToken] = useState<string | null>(null);
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [workspaces, setWorkspaces] = useState<Workspace[]>([]);
  const [selectedWorkspace, setSelectedWorkspace] = useState<Workspace | null>(null);
  const [items, setItems] = useState<FileItem[]>([]);
  const [selectedFile, setSelectedFile] = useState<FileItem | null>(null);
  const [fileContent, setFileContent] = useState('');
  const [comments, setComments] = useState<Comment[]>([]);
  const [newComment, setNewComment] = useState('');
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (token) {
      request<Workspace[]>(serverUrl, '/api/workspaces', {}, token).then(setWorkspaces).catch(setErrorMsg);
    }
  }, [token, serverUrl]);

  const setErrorMsg = (err: any) => setError(err instanceof Error ? err.message : String(err));

  const login = async () => {
    setError('');
    try {
      const res = await request<{ access_token: string; user: User }>(serverUrl, '/api/auth/login', {
        method: 'POST',
        body: JSON.stringify({ email, password }),
      });
      setToken(res.access_token);
    } catch (err) {
      setErrorMsg(err);
    }
  };

  const loadItems = (workspaceId: string) => {
    setLoading(true);
    request<FileItem[]>(serverUrl, `/api/workspaces/${workspaceId}/items`, {}, token!)
      .then(setItems)
      .catch(setErrorMsg)
      .finally(() => setLoading(false));
  };

  const openWorkspace = (ws: Workspace) => {
    setSelectedWorkspace(ws);
    loadItems(ws.id);
  };

  const openFile = async (file: FileItem) => {
    if (file.type === 'folder') return;
    setSelectedFile(file);
    setLoading(true);
    try {
      const content = await fetch(`${serverUrl}/api/items/${file.id}/content`, {
        headers: { Authorization: `Bearer ${token}` },
      }).then((r) => r.text());
      setFileContent(content);
      const cmts = await request<Comment[]>(serverUrl, `/api/items/${file.id}/comments`, {}, token!);
      setComments(cmts);
    } catch (err) {
      setErrorMsg(err);
    } finally {
      setLoading(false);
    }
  };

  const postComment = async () => {
    if (!selectedFile || !newComment.trim()) return;
    try {
      await request(serverUrl, `/api/items/${selectedFile.id}/comments`, {
        method: 'POST',
        body: JSON.stringify({ content: newComment }),
      }, token!);
      setNewComment('');
      const cmts = await request<Comment[]>(serverUrl, `/api/items/${selectedFile.id}/comments`, {}, token!);
      setComments(cmts);
    } catch (err) {
      setErrorMsg(err);
    }
  };

  if (!token) {
    return (
      <SafeAreaView style={styles.container}>
        <Text style={styles.title}>DevBox</Text>
        {error ? <Text style={styles.error}>{error}</Text> : null}
        <TextInput
          style={styles.input}
          placeholder="Server URL (e.g. http://192.168.1.5:8080)"
          autoCapitalize="none"
          autoCorrect={false}
          keyboardType="url"
          value={serverUrl}
          onChangeText={setServerUrl}
        />
        <TextInput
          style={styles.input}
          placeholder="Email"
          autoCapitalize="none"
          value={email}
          onChangeText={setEmail}
        />
        <TextInput
          style={styles.input}
          placeholder="Password"
          secureTextEntry
          value={password}
          onChangeText={setPassword}
        />
        <Button title="Sign In" onPress={login} />
        <StatusBar style="auto" />
      </SafeAreaView>
    );
  }

  if (selectedFile) {
    return (
      <SafeAreaView style={styles.container}>
        <View style={styles.header}>
          <TouchableOpacity onPress={() => setSelectedFile(null)}>
            <Text style={styles.back}>← Back</Text>
          </TouchableOpacity>
          <Text style={styles.title}>{selectedFile.name}</Text>
        </View>
        {loading ? (
          <ActivityIndicator style={{ marginTop: 20 }} />
        ) : (
          <View style={{ flex: 1 }}>
            <View style={styles.fileContent}>
              <Text style={styles.mono}>{fileContent || '<empty file>'}</Text>
            </View>
            <Text style={styles.sectionTitle}>Comments</Text>
            <FlatList
              data={comments}
              keyExtractor={(c) => c.id}
              renderItem={({ item }) => (
                <View style={styles.comment}>
                  <Text style={styles.commentAuthor}>{item.author?.name || item.author?.email}</Text>
                  <Text>{item.content}</Text>
                </View>
              )}
            />
            <View style={styles.commentInputRow}>
              <TextInput
                style={styles.commentInput}
                placeholder="Add comment..."
                value={newComment}
                onChangeText={setNewComment}
              />
              <Button title="Post" onPress={postComment} />
            </View>
          </View>
        )}
        <StatusBar style="auto" />
      </SafeAreaView>
    );
  }

  if (selectedWorkspace) {
    return (
      <SafeAreaView style={styles.container}>
        <View style={styles.header}>
          <TouchableOpacity onPress={() => setSelectedWorkspace(null)}>
            <Text style={styles.back}>← Workspaces</Text>
          </TouchableOpacity>
          <Text style={styles.title}>{selectedWorkspace.name}</Text>
        </View>
        {loading ? (
          <ActivityIndicator style={{ marginTop: 20 }} />
        ) : (
          <FlatList
            data={items}
            keyExtractor={(item) => item.id}
            renderItem={({ item }) => (
              <TouchableOpacity style={styles.item} onPress={() => openFile(item)}>
                <Text style={styles.itemName}>
                  {item.type === 'folder' ? '📁 ' : '📄 '} {item.name}
                </Text>
              </TouchableOpacity>
            )}
          />
        )}
        <StatusBar style="auto" />
      </SafeAreaView>
    );
  }

  return (
    <SafeAreaView style={styles.container}>
      <Text style={styles.title}>Workspaces</Text>
      {error ? <Text style={styles.error}>{error}</Text> : null}
      <FlatList
        data={workspaces}
        keyExtractor={(ws) => ws.id}
        renderItem={({ item }) => (
          <TouchableOpacity style={styles.item} onPress={() => openWorkspace(item)}>
            <Text style={styles.itemName}>{item.name}</Text>
          </TouchableOpacity>
        )}
      />
      <StatusBar style="auto" />
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: '#fff',
    padding: 16,
  },
  title: {
    fontSize: 24,
    fontWeight: 'bold',
    marginBottom: 16,
  },
  input: {
    borderWidth: 1,
    borderColor: '#ccc',
    borderRadius: 8,
    padding: 12,
    marginBottom: 12,
    width: '100%',
  },
  error: {
    color: 'red',
    marginBottom: 12,
  },
  header: {
    flexDirection: 'row',
    alignItems: 'center',
    marginBottom: 16,
    gap: 12,
  },
  back: {
    color: '#007AFF',
    fontSize: 16,
  },
  item: {
    paddingVertical: 12,
    borderBottomWidth: 1,
    borderBottomColor: '#eee',
  },
  itemName: {
    fontSize: 16,
  },
  fileContent: {
    flex: 1,
    backgroundColor: '#f5f5f5',
    padding: 12,
    borderRadius: 8,
    marginBottom: 12,
  },
  mono: {
    fontFamily: 'monospace',
    fontSize: 12,
  },
  sectionTitle: {
    fontSize: 18,
    fontWeight: 'bold',
    marginBottom: 8,
  },
  comment: {
    padding: 8,
    borderBottomWidth: 1,
    borderBottomColor: '#eee',
  },
  commentAuthor: {
    fontWeight: 'bold',
    fontSize: 12,
    color: '#666',
  },
  commentInputRow: {
    flexDirection: 'row',
    alignItems: 'center',
    gap: 8,
    marginTop: 8,
  },
  commentInput: {
    flex: 1,
    borderWidth: 1,
    borderColor: '#ccc',
    borderRadius: 8,
    padding: 8,
  },
});
