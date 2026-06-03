registerPage('krs', async function(container) {
    const res = await api('/krs');
    const list = (res && res.data) || [];
    const user = getUser();

    container.innerHTML = `
        <div class="page-header"><h1>📋 Kartu Rencana Studi</h1><p>Pendaftaran mata pelajaran per semester</p></div>
        <div class="card">
            <div class="card-header"><div class="card-title">Daftar KRS</div><button class="btn btn-primary" onclick="addKrs()">+ Buat KRS</button></div>
            <div class="table-wrapper"><table><thead><tr><th>Santri</th><th>Semester</th><th>Tahun Ajaran</th><th>Total SKS</th><th>Status</th><th>Aksi</th></tr></thead>
            <tbody>${list.map(k => `<tr><td>${k.santri_nama||'-'}</td><td>${k.semester}</td><td>${k.tahun_ajaran}</td><td>${k.total_sks}</td><td>${statusBadge(k.status)}</td><td><button class="btn btn-ghost btn-sm" onclick="viewKrs(${k.id})">👁️</button> ${user.role==='admin'?`<button class="btn btn-gold btn-sm" onclick="approveKrs(${k.id})">✅</button>`:''}</td></tr>`).join('') || '<tr><td colspan="6"><div class="empty-state"><h3>Belum ada KRS</h3></div></td></tr>'}</tbody></table></div>
        </div>`;
});

window.addKrs = function() {
    const body = `
        ${formField('Santri ID', 'santri_id', 'number', '')}
        <div class="grid-2">
            ${formField('Semester', 'semester', 'number', 1)}
            ${formField('Tahun Ajaran', 'tahun_ajaran', 'text', '2024/2025')}
        </div>
        <div class="form-group"><label>Mata Pelajaran IDs (pisah koma)</label><input class="form-control" name="mp_ids" placeholder="Contoh: 1,2,3,4"></div>`;
    showModal('Buat KRS Baru', body, async () => {
        const d = getFormData(document.querySelector('.modal-body'));
        const mpIds = (d.mp_ids||'').split(',').map(x => parseInt(x.trim())).filter(x => x > 0);
        const data = { santri_id: parseInt(d.santri_id), semester: parseInt(d.semester), tahun_ajaran: d.tahun_ajaran, mata_pelajaran_ids: mpIds };
        const res = await api('/krs', { method: 'POST', body: JSON.stringify(data) });
        if (res.success) { showToast('KRS berhasil dibuat'); closeModal(); loadCurrentPage(); }
        else showToast(res.message, 'error');
    });
};

window.viewKrs = async function(id) {
    const res = await api('/krs/' + id);
    if (!res.success) return;
    const k = res.data.krs;
    const details = res.data.details || [];
    const body = `<p><strong>Semester:</strong> ${k.semester} | <strong>Tahun:</strong> ${k.tahun_ajaran} | <strong>Status:</strong> ${statusBadge(k.status)} | <strong>Total SKS:</strong> ${k.total_sks}</p>
        <table style="margin-top:16px"><thead><tr><th>Kode</th><th>Mata Pelajaran</th><th>SKS</th><th>Jenis</th></tr></thead>
        <tbody>${details.map(m => `<tr><td>${m.kode}</td><td>${m.nama}</td><td>${m.sks}</td><td>${m.jenis}</td></tr>`).join('')}</tbody></table>`;
    showModal('Detail KRS', body, null);
    const saveBtn = document.getElementById('modal-save-btn');
    if (saveBtn) saveBtn.style.display = 'none';
};

window.approveKrs = async function(id) {
    const res = await api('/krs/' + id, { method: 'PUT', body: JSON.stringify({ status: 'disetujui' }) });
    if (res.success) { showToast('KRS disetujui'); loadCurrentPage(); }
    else showToast(res.message, 'error');
};
