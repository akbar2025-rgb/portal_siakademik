registerPage('matakuliah', async function(container) {
    const res = await api('/matakuliah');
    const list = (res && res.data) || [];

    container.innerHTML = `
        <div class="page-header"><h1>📚 Mata Pelajaran</h1><p>Kelola mata pelajaran diniyah dan formal</p></div>
        <div class="card">
            <div class="card-header"><div class="card-title">Daftar Mata Pelajaran</div><button class="btn btn-primary" onclick="addMapel()">+ Tambah</button></div>
            <div class="table-wrapper"><table><thead><tr><th>Kode</th><th>Nama</th><th>Jenis</th><th>SKS</th><th>Semester</th><th>Aksi</th></tr></thead>
            <tbody>${list.map(m => `<tr><td><span class="badge badge-${m.jenis==='diniyah'?'gold':'info'}">${m.kode}</span></td><td>${m.nama}</td><td>${m.jenis==='diniyah'?'📿 Diniyah':'📘 Formal'}</td><td>${m.sks}</td><td>${m.semester}</td><td><button class="btn btn-ghost btn-sm" onclick="editMapel(${m.id})">✏️</button> <button class="btn btn-danger btn-sm" onclick="deleteMapel(${m.id})">🗑️</button></td></tr>`).join('') || '<tr><td colspan="6"><div class="empty-state"><h3>Belum ada data</h3></div></td></tr>'}</tbody></table></div>
        </div>`;
});

function mapelForm(m = {}) {
    return `<div class="grid-2">
        ${formField('Kode', 'kode', 'text', m.kode || '')}
        ${formField('Nama', 'nama', 'text', m.nama || '')}
        ${formField('Jenis', 'jenis', 'text', m.jenis || 'diniyah', [{value:'diniyah',label:'Diniyah'},{value:'formal',label:'Formal'}])}
        ${formField('SKS', 'sks', 'number', m.sks || 2)}
        ${formField('Semester', 'semester', 'number', m.semester || 1)}
        ${formField('Guru ID', 'guru_id', 'number', m.guru_id || 0)}
    </div>
    ${formField('Deskripsi', 'deskripsi', 'text', m.deskripsi || '')}`;
}

window.addMapel = function() {
    showModal('Tambah Mata Pelajaran', mapelForm(), async () => {
        const data = getFormData(document.querySelector('.modal-body'));
        data.sks = parseInt(data.sks); data.semester = parseInt(data.semester); data.guru_id = parseInt(data.guru_id);
        const res = await api('/matakuliah', { method: 'POST', body: JSON.stringify(data) });
        if (res.success) { showToast('Berhasil ditambahkan'); closeModal(); loadCurrentPage(); }
        else showToast(res.message, 'error');
    });
};

window.editMapel = async function(id) {
    const res = await api('/matakuliah/' + id);
    if (!res.success) return;
    showModal('Edit Mata Pelajaran', mapelForm(res.data), async () => {
        const data = getFormData(document.querySelector('.modal-body'));
        data.sks = parseInt(data.sks); data.semester = parseInt(data.semester); data.guru_id = parseInt(data.guru_id);
        const r = await api('/matakuliah/' + id, { method: 'PUT', body: JSON.stringify(data) });
        if (r.success) { showToast('Berhasil diupdate'); closeModal(); loadCurrentPage(); }
        else showToast(r.message, 'error');
    });
};

window.deleteMapel = async function(id) {
    if (!confirm('Hapus mata pelajaran ini?')) return;
    const res = await api('/matakuliah/' + id, { method: 'DELETE' });
    if (res.success) { showToast('Berhasil dihapus'); loadCurrentPage(); }
    else showToast(res.message, 'error');
};
