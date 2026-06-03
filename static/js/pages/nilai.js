registerPage('nilai', async function(container) {
    const res = await api('/nilai');
    const list = (res && res.data) || [];
    const user = getUser();
    const canAdd = user.role === 'admin' || user.role === 'ustadz';

    container.innerHTML = `
        <div class="page-header"><h1>📝 Nilai</h1><p>Input dan lihat nilai santri</p></div>
        <div class="card">
            <div class="card-header"><div class="card-title">Daftar Nilai</div>${canAdd ? '<button class="btn btn-primary" onclick="addNilai()">+ Input Nilai</button>' : ''}</div>
            <div class="table-wrapper"><table><thead><tr><th>Santri</th><th>Mata Pelajaran</th><th>Semester</th><th>Tugas</th><th>UTS</th><th>UAS</th><th>Akhir</th><th>Huruf</th><th>Bobot</th><th>Aksi</th></tr></thead>
            <tbody>${list.map(n => `<tr><td>${n.santri_nama||'-'}</td><td>${n.mapel_nama||'-'}</td><td>${n.semester}</td><td>${n.tugas}</td><td>${n.uts}</td><td>${n.uas}</td><td><strong>${n.nilai_akhir.toFixed(1)}</strong></td><td>${nilaiHurufBadge(n.nilai_huruf)}</td><td>${n.bobot.toFixed(1)}</td><td>${canAdd?`<button class="btn btn-ghost btn-sm" onclick="editNilai(${n.id})">✏️</button>`:''}</td></tr>`).join('') || '<tr><td colspan="10"><div class="empty-state"><h3>Belum ada data nilai</h3></div></td></tr>'}</tbody></table></div>
        </div>`;
});

function nilaiForm(n = {}) {
    return `<div class="grid-2">
        ${formField('Santri ID', 'santri_id', 'number', n.santri_id || 0)}
        ${formField('Mata Pelajaran ID', 'mata_pelajaran_id', 'number', n.mata_pelajaran_id || 0)}
        ${formField('Semester', 'semester', 'number', n.semester || 1)}
        ${formField('Tahun Ajaran', 'tahun_ajaran', 'text', n.tahun_ajaran || '2024/2025')}
        ${formField('Nilai Tugas', 'tugas', 'number', n.tugas || 0)}
        ${formField('Nilai UTS', 'uts', 'number', n.uts || 0)}
        ${formField('Nilai UAS', 'uas', 'number', n.uas || 0)}
    </div>
    <p style="color:var(--text-muted);font-size:12px;margin-top:8px">* Nilai akhir dihitung otomatis: Tugas 30% + UTS 30% + UAS 40%</p>`;
}

window.addNilai = function() {
    showModal('Input Nilai', nilaiForm(), async () => {
        const data = getFormData(document.querySelector('.modal-body'));
        data.santri_id=parseInt(data.santri_id); data.mata_pelajaran_id=parseInt(data.mata_pelajaran_id); data.semester=parseInt(data.semester);
        data.tugas=parseFloat(data.tugas); data.uts=parseFloat(data.uts); data.uas=parseFloat(data.uas);
        const res = await api('/nilai', { method: 'POST', body: JSON.stringify(data) });
        if (res.success) { showToast('Nilai berhasil ditambahkan'); closeModal(); loadCurrentPage(); }
        else showToast(res.message, 'error');
    });
};

window.editNilai = async function(id) {
    const res = await api('/nilai/' + id);
    if (!res.success) return;
    showModal('Edit Nilai', nilaiForm(res.data), async () => {
        const data = getFormData(document.querySelector('.modal-body'));
        data.santri_id=parseInt(data.santri_id); data.mata_pelajaran_id=parseInt(data.mata_pelajaran_id); data.semester=parseInt(data.semester);
        data.tugas=parseFloat(data.tugas); data.uts=parseFloat(data.uts); data.uas=parseFloat(data.uas);
        const r = await api('/nilai/' + id, { method: 'PUT', body: JSON.stringify(data) });
        if (r.success) { showToast('Nilai berhasil diupdate'); closeModal(); loadCurrentPage(); }
        else showToast(r.message, 'error');
    });
};
