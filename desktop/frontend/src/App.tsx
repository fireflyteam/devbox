import {useEffect, useState} from 'react';
import './App.css';
import {
    Login,
    ListWorkspaces,
    StartSync,
    StopSync,
    SyncStatus,
    TriggerSync,
    SetServerURL,
} from "../wailsjs/go/main/App";

interface Workspace {
    id: string;
    name: string;
}

function App() {
    const [serverURL, setServerURL] = useState("http://localhost:8080");
    const [email, setEmail] = useState("");
    const [password, setPassword] = useState("");
    const [loggedIn, setLoggedIn] = useState(false);
    const [workspaces, setWorkspaces] = useState<Workspace[]>([]);
    const [selectedWorkspace, setSelectedWorkspace] = useState("");
    const [folderPath, setFolderPath] = useState("");
    const [status, setStatus] = useState("not running");
    const [message, setMessage] = useState("");

    useEffect(() => {
        const interval = setInterval(() => {
            if (loggedIn) {
                SyncStatus().then(setStatus);
            }
        }, 1000);
        return () => clearInterval(interval);
    }, [loggedIn]);

    const handleLogin = async () => {
        try {
            await SetServerURL(serverURL);
            const msg = await Login(email, password);
            setLoggedIn(true);
            setMessage(msg);
            const ws = await ListWorkspaces();
            setWorkspaces(ws);
            if (ws.length > 0) {
                setSelectedWorkspace(ws[0].id);
            }
        } catch (err: any) {
            setMessage("Login failed: " + err);
        }
    };

    const handleStartSync = async () => {
        try {
            const msg = await StartSync(selectedWorkspace, folderPath);
            setMessage(msg);
        } catch (err: any) {
            setMessage("Failed to start sync: " + err);
        }
    };

    const handleStopSync = async () => {
        setMessage(await StopSync());
    };

    const handleTriggerSync = async () => {
        setMessage(await TriggerSync());
    };

    return (
        <div id="App" style={{padding: 24, fontFamily: 'sans-serif'}}>
            <h1>DevBox Desktop</h1>

            {!loggedIn ? (
                <div style={{display: 'flex', flexDirection: 'column', gap: 12, maxWidth: 400}}>
                    <input
                        placeholder="Server URL"
                        value={serverURL}
                        onChange={(e) => setServerURL(e.target.value)}
                    />
                    <input
                        placeholder="Email"
                        value={email}
                        onChange={(e) => setEmail(e.target.value)}
                    />
                    <input
                        placeholder="Password"
                        type="password"
                        value={password}
                        onChange={(e) => setPassword(e.target.value)}
                    />
                    <button onClick={handleLogin}>Sign In</button>
                </div>
            ) : (
                <div style={{display: 'flex', flexDirection: 'column', gap: 12, maxWidth: 600}}>
                    <div>
                        <label>Workspace: </label>
                        <select
                            value={selectedWorkspace}
                            onChange={(e) => setSelectedWorkspace(e.target.value)}
                        >
                            {workspaces.map((ws) => (
                                <option key={ws.id} value={ws.id}>{ws.name}</option>
                            ))}
                        </select>
                    </div>
                    <input
                        placeholder="Local folder path"
                        value={folderPath}
                        onChange={(e) => setFolderPath(e.target.value)}
                    />
                    <div style={{display: 'flex', gap: 12}}>
                        <button onClick={handleStartSync}>Start Sync</button>
                        <button onClick={handleStopSync}>Stop Sync</button>
                        <button onClick={handleTriggerSync}>Sync Now</button>
                    </div>
                    <div>Status: <strong>{status}</strong></div>
                </div>
            )}

            {message && (
                <div style={{marginTop: 16, padding: 12, background: '#1a1a1a', borderRadius: 8}}>
                    {message}
                </div>
            )}
        </div>
    )
}

export default App
