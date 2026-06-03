// ============ API CLIENT ============
const API_BASE = '/api/v1';

function getToken() { return localStorage.getItem('token'); }
function getUser() { try { return JSON.parse(localStorage.getItem('user')); } catch(e) { return null; } }
function setAuth(token, user) { localStorage.setItem('token', token); localStorage.setItem('user', JSON.stringify(user)); }
function clearAuth() { localStorage.removeItem('token'); localStorage.removeItem('user'); }

async function api(path, opts = {}) {
    const headers = { 'Content-Type': 'application/json' };
    const token = getToken();
    if (token) headers['Authorization'] = 'Bearer ' + token;
    const res = await fetch(API_BASE + path, { ...opts, headers });
    if (res.status === 401) { clearAuth(); window.location.href = '/login'; return; }
    return res.json();
}

// ============ TOAST ============
function showToast(msg, type = 'success') {
    let container = document.getElementById('toast-container');
    if (!container) { container = document.createElement('div'); container.id = 'toast-container'; container.className = 'toast-container'; document.body.appendChild(container); }
    const toast = document.createElement('div');
    toast.className = 'toast toast-' + type;
    toast.textContent = msg;
    container.appendChild(toast);
    setTimeout(() => { toast.style.opacity = '0'; setTimeout(() => toast.remove(), 300); }, 3000);
}

// ============ MODAL ============
function showModal(title, bodyHTML, onSave) {
    closeModal();
    const overlay = document.createElement('div');
    overlay.className = 'modal-overlay';
    overlay.id = 'modal-overlay';
    overlay.innerHTML = `<div class="modal"><div class="modal-header"><h3>${title}</h3><button class="modal-close" onclick="closeModal()">✕</button></div><div class="modal-body">${bodyHTML}</div><div class="modal-footer"><button class="btn btn-ghost" onclick="closeModal()">Batal</button><button class="btn btn-primary" id="modal-save-btn">Simpan</button></div></div>`;
    document.body.appendChild(overlay);
    overlay.addEventListener('click', e => { if (e.target === overlay) closeModal(); });
    if (onSave) document.getElementById('modal-save-btn').addEventListener('click', onSave);
}

function closeModal() { const m = document.getElementById('modal-overlay'); if (m) m.remove(); }

// ============ ROUTER ============
const pages = {};
function registerPage(name, loadFn) { pages[name] = loadFn; }

function navigateTo(page) {
    window.location.hash = '#' + page;
}

function loadCurrentPage() {
    const hash = window.location.hash.slice(1) || 'dashboard';
    document.querySelectorAll('.nav-item').forEach(el => {
        el.classList.toggle('active', el.dataset.page === hash);
    });
    const content = document.getElementById('page-content');
    if (content && pages[hash]) {
        content.innerHTML = '<div class="loading"><div class="spinner"></div></div>';
        pages[hash](content);
    }
}

window.addEventListener('hashchange', loadCurrentPage);

// ============ INIT APP ============
function initApp() {
    const user = getUser();
    if (!user) { window.location.href = '/login'; return; }

    // Set user info
    const nameEl = document.getElementById('user-display-name');
    const roleEl = document.getElementById('user-display-role');
    const avatarEl = document.getElementById('user-display-avatar');
    if (nameEl) nameEl.textContent = user.nama;
    if (roleEl) roleEl.textContent = user.role;
    if (avatarEl) avatarEl.textContent = user.nama.charAt(0).toUpperCase();

    // Nav visibility by role
    document.querySelectorAll('.nav-item[data-role]').forEach(el => {
        const roles = el.dataset.role.split(',');
        if (!roles.includes(user.role) && !roles.includes('all')) el.style.display = 'none';
    });

    // Nav click handlers
    document.querySelectorAll('.nav-item').forEach(el => {
        el.addEventListener('click', () => navigateTo(el.dataset.page));
    });

    // Logout
    const logoutBtn = document.getElementById('btn-logout');
    if (logoutBtn) logoutBtn.addEventListener('click', () => { clearAuth(); window.location.href = '/login'; });

    // Theme toggle
    initThemeToggle();

    loadCurrentPage();
}

// ============ THEME SWITCHER ============
function getTheme() { return localStorage.getItem('theme') || 'dark'; }

function applyTheme(theme) {
    document.documentElement.setAttribute('data-theme', theme);
    localStorage.setItem('theme', theme);
    updateThemeButton(theme);
}

function updateThemeButton(theme) {
    const icon = document.querySelector('#btn-theme-toggle .toggle-icon');
    const label = document.getElementById('theme-label');
    if (icon) icon.textContent = theme === 'dark' ? '☀️' : '🌙';
    if (label) label.textContent = theme === 'dark' ? 'Mode Terang' : 'Mode Gelap';
}

function initThemeToggle() {
    const savedTheme = getTheme();
    applyTheme(savedTheme);
    const btn = document.getElementById('btn-theme-toggle');
    if (btn) {
        btn.addEventListener('click', () => {
            const current = getTheme();
            const next = current === 'dark' ? 'light' : 'dark';
            applyTheme(next);
        });
    }
}

// Apply saved theme immediately (before initApp for login page too)
(function() {
    const saved = localStorage.getItem('theme') || 'dark';
    document.documentElement.setAttribute('data-theme', saved);
})();

// ============ HELPERS ============
function formatDate(d) {
    if (!d) return '-';
    const date = new Date(d);
    return date.toLocaleDateString('id-ID', { day: '2-digit', month: 'short', year: 'numeric' });
}

function statusBadge(status) {
    const map = { 'aktif': 'success', 'nonaktif': 'danger', 'alumni': 'info', 'selesai': 'success', 'proses': 'warning', 'belum': 'danger', 'draft': 'warning', 'diajukan': 'info', 'disetujui': 'success', 'ditolak': 'danger' };
    return `<span class="badge badge-${map[status] || 'info'}">${status}</span>`;
}

function nilaiHurufBadge(huruf) {
    const map = { 'A': 'success', 'A-': 'success', 'B+': 'gold', 'B': 'gold', 'B-': 'warning', 'C+': 'warning', 'C': 'warning', 'D': 'danger', 'E': 'danger' };
    return `<span class="badge badge-${map[huruf] || 'info'}">${huruf}</span>`;
}

function formField(label, name, type = 'text', value = '', options = null) {
    if (options) {
        const opts = options.map(o => `<option value="${o.value}" ${o.value == value ? 'selected' : ''}>${o.label}</option>`).join('');
        return `<div class="form-group"><label>${label}</label><select class="form-control" name="${name}">${opts}</select></div>`;
    }
    return `<div class="form-group"><label>${label}</label><input class="form-control" type="${type}" name="${name}" value="${value}" placeholder="${label}"></div>`;
}

function getFormData(container) {
    const data = {};
    container.querySelectorAll('input, select, textarea').forEach(el => {
        if (el.name) {
            if (el.type === 'number') data[el.name] = parseFloat(el.value) || 0;
            else data[el.name] = el.value;
        }
    });
    return data;
}
