const COLORS = {
  markdown_link: '#7aa2f7',
  markdown_wikilink: '#0ece6a',
  c_include: '#e0af68',
  rust_use: '#ff9e64',
  rust_mod: '#f7768e',
  bazel_dep: '#bb9af7'
};

const TYPE_COLORS = {
  md: '#9ece6a', markdown: '#9ece6a',
  c: '#e0af68', h: '#e0af68', cpp: '#e0af68', hpp: '#e0af68', cc: '#e0af68', hh: '#e0af68',
  rs: '#ff9e64',
  py: '#7aa2f7',
  go: '#73daca',
  js: '#f0db4f',
  toml: '#7dcfff', yaml: '#7dcfff', yml: '#7dcfff', json: '#7dcfff',
  BUILD: '#bb9af7', bazel: '#bb9af7', bzl: '#bb9af7',
  css: '#7aa2f7', html: '#ff9e64',
};

// Colors for top-level directory clusters (used in the graph view).
const DIR_COLORS = {
  zettelkasten: '#9ece6a',
  journal:      '#7aa2f7',
  wiki:         '#bb9af7',
  apps:         '#ff9e64',
  docs:         '#e0af68',
  inbox:        '#f7768e',
  books:        '#73daca',
  lab:          '#7dcfff',
  libs:         '#b9f27c',
  archive:      '#a9b1d6',
  toolchain:    '#c0caf5',
};

function topDir(path) { return path.split('/')[0]; }
function dirColor(path) { return DIR_COLORS[topDir(path)] || '#565f89'; }

function buildDirPositions(nodes, W, H) {
  const R1 = Math.min(W, H) * 0.34;
  const R2 = Math.min(W, H) * 0.10;
  const depth1 = [...new Set(nodes.map(n => n.path.split('/')[0]))].sort();
  const depth2ByParent = {};
  nodes.forEach(n => {
    const parts = n.path.split('/');
    if (parts.length < 2) return;
    const d2 = parts[0] + '/' + parts[1];
    if (!depth2ByParent[parts[0]]) depth2ByParent[parts[0]] = new Set();
    depth2ByParent[parts[0]].add(d2);
  });
  const pos = {};
  if (depth1.length === 1) {
    pos[depth1[0]] = { x: W / 2, y: H / 2 };
  } else {
    depth1.forEach((d, i) => {
      const a = (2 * Math.PI * i / depth1.length) - Math.PI / 2;
      pos[d] = { x: W / 2 + R1 * Math.cos(a), y: H / 2 + R1 * Math.sin(a) };
    });
  }
  Object.entries(depth2ByParent).forEach(([d1, set]) => {
    const parent = pos[d1];
    if (!parent) return;
    const children = [...set].sort();
    if (children.length === 1) {
      pos[children[0]] = { x: parent.x, y: parent.y };
    } else {
      children.forEach((d2, i) => {
        const a = (2 * Math.PI * i / children.length) - Math.PI / 2;
        pos[d2] = { x: parent.x + R2 * Math.cos(a), y: parent.y + R2 * Math.sin(a) };
      });
    }
  });
  return pos;
}

function nodeClusterPos(path, dirPos, W, H) {
  if (!path) return { x: W / 2, y: H / 2 };
  const parts = path.split('/');
  if (parts.length >= 2 && dirPos[parts[0] + '/' + parts[1]])
    return dirPos[parts[0] + '/' + parts[1]];
  if (dirPos[parts[0]]) return dirPos[parts[0]];
  return { x: W / 2, y: H / 2 };
}

async function fetchJSON(url) { const res = await fetch(url); if (!res.ok) throw new Error(res.status); return res.json(); }
function esc(s) { return String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;'); }
function el(id) { return document.getElementById(id); }
function card(label, value) { return '<div class="stat-card"><div class="label">'+esc(label)+'</div><div class="value">'+value+'</div></div>'; }
function fileColor(ext) { return TYPE_COLORS[ext.toLowerCase()] || '#a9b1d6'; }
function mkEl(tag) { return document.createElement(tag); }
