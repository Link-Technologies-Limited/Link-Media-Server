import React, { useEffect, useState } from 'react';

function StatusCard({ title, value, tone }) {
  return (
    <div className={`stat-card ${tone || ''}`.trim()}>
      <p className="stat-label">{title}</p>
      <h3 className="stat-value">{value}</h3>
    </div>
  );
}

export default function App() {
  const [docs, setDocs] = useState(null);
  const [extensions, setExtensions] = useState([]);
  const [error, setError] = useState('');

  useEffect(() => {
    const load = async () => {
      try {
        const docsResp = await fetch('/api/docs');
        if (docsResp.ok) {
          setDocs(await docsResp.json());
        }
      } catch (err) {
        setError('Unable to reach API docs endpoint.');
      }

      try {
        const extResp = await fetch('/api/extensions');
        if (extResp.ok) {
          setExtensions(await extResp.json());
        }
      } catch (err) {
        setError((prev) => prev || 'Unable to reach extensions endpoint.');
      }
    };

    load();
  }, []);

  return (
    <div className="app-layout">
      <aside className="sidebar">
        <div className="sidebar-logo">
          <div className="logo-mark">LS</div>
          <div>
            <p className="logo-title">Link Media Server</p>
            <p className="logo-subtitle">React UI</p>
          </div>
        </div>
        <nav className="sidebar-nav">
          <button className="nav-item active">Dashboard</button>
          <button className="nav-item">Libraries</button>
          <button className="nav-item">Uploads</button>
          <button className="nav-item">Extensions</button>
          <button className="nav-item">Settings</button>
        </nav>
        <div className="sidebar-footer">
          <p className="text-muted">Built on Vite + React</p>
        </div>
      </aside>

      <main className="main-content">
        <div className="view-container">
          <header className="page-header">
            <div>
              <h1>MediaServer Dashboard</h1>
              <p className="text-muted">React pipeline ready for extensions and custom views.</p>
            </div>
            <div className="header-actions">
              <button className="btn btn-secondary">Open API Docs</button>
              <button className="btn btn-primary">Connect</button>
            </div>
          </header>

          {error && <div className="error">{error}</div>}

          <section className="stats-grid">
            <StatusCard title="API Version" value={docs?.version || 'unknown'} tone="accent" />
            <StatusCard title="Endpoints" value={docs ? Object.keys(docs.endpoints || {}).length : '...'} />
            <StatusCard title="Extensions" value={extensions.length} />
            <StatusCard title="UI Mode" value="React" tone="success" />
          </section>

          <section className="panel">
            <div className="panel-header">
              <h2>Extensions</h2>
              <span className="text-muted">Installed extensions from /extensions</span>
            </div>
            <div className="panel-body">
              {extensions.length === 0 ? (
                <p className="text-muted">No extensions detected. Drop an extension into the extensions folder.</p>
              ) : (
                <div className="extension-grid">
                  {extensions.map((ext) => (
                    <div className="extension-card" key={ext.manifest?.id || ext.manifest?.name}>
                      <h3>{ext.manifest?.name}</h3>
                      <p className="text-muted">{ext.manifest?.description || 'No description.'}</p>
                      <div className="extension-meta">
                        <span>v{ext.manifest?.version || '0.0.0'}</span>
                        <span>{ext.manifest?.enabled ? 'enabled' : 'disabled'}</span>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </section>
        </div>
      </main>
    </div>
  );
}
