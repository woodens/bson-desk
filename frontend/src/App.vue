<template>
  <main class="app-shell" aria-label="BSON Desk Studio Utility workspace">
    <aside class="connection-rail" aria-label="Connection groups">
      <div class="brand-block">
        <div class="brand-mark" aria-hidden="true">BD</div>
        <div>
          <h1>BSON Desk</h1>
          <p>Studio Utility</p>
        </div>
      </div>

      <section class="rail-section">
        <div class="section-heading">
          <span>Connections</span>
          <button class="icon-button" title="Add connection" aria-label="Add connection">+</button>
        </div>
        <button class="connection-item active">
          <span class="status-dot connected" aria-hidden="true"></span>
          <span class="connection-name">Local MongoDB</span>
          <span class="connection-meta">localhost</span>
        </button>
        <button class="connection-item">
          <span class="status-dot idle" aria-hidden="true"></span>
          <span class="connection-name">Atlas Demo</span>
          <span class="connection-meta">srv</span>
        </button>
      </section>
    </aside>

    <aside class="connection-tree" aria-label="Database and collection tree">
      <div class="tree-toolbar">
        <input aria-label="Search collections" placeholder="Search collections" />
        <button class="icon-button" title="Refresh" aria-label="Refresh collections">R</button>
      </div>

      <div class="tree-group">
        <div class="tree-database">sample_mflix</div>
        <button class="tree-collection selected">movies</button>
        <button class="tree-collection">comments</button>
        <button class="tree-collection">users</button>
      </div>

      <div class="tree-group">
        <div class="tree-database">admin</div>
        <button class="tree-collection">system.version</button>
      </div>
    </aside>

    <section class="workspace" aria-label="Collection workspace">
      <header class="workspace-header">
        <div>
          <p class="eyebrow">sample_mflix.movies</p>
          <h2>movies</h2>
        </div>
        <div class="header-actions">
          <button>Insert</button>
          <button>Export</button>
          <button class="danger">Delete</button>
        </div>
      </header>

      <nav class="workspace-tabs" aria-label="Workspace tabs">
        <button class="active">Documents</button>
        <button>Query</button>
        <button>Indexes</button>
        <button>History</button>
      </nav>

      <div class="document-stage">
        <section class="query-strip" aria-label="Query controls">
          <code>{'{ "year": { "$gte": 2000 } }'}</code>
          <button>Run</button>
        </section>

        <section class="document-grid" aria-label="Documents">
          <article class="document-row selected">
            <span class="row-index">1</span>
            <pre>{
  "_id": ObjectId("573a1390f29313caabcd42e8"),
  "title": "Back to the Future",
  "year": 1985,
  "genres": ["Adventure", "Comedy", "Sci-Fi"]
}</pre>
          </article>
          <article class="document-row">
            <span class="row-index">2</span>
            <pre>{
  "_id": ObjectId("573a1394f29313caabcde9ef"),
  "title": "Spirited Away",
  "year": 2001,
  "genres": ["Animation", "Family"]
}</pre>
          </article>
        </section>
      </div>

      <footer class="status-bar">
        <span>2 documents</span>
        <span>Limit 100</span>
        <span>Connected</span>
      </footer>
    </section>
  </main>
</template>
