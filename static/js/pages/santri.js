registerPage('santri', async function(container) {
    const res = await api('/santri');
    const list = (res && res.data) || [];

    container.innerHTML = `
        <div class="page-header"><h1>👨‍🎓 Data Santri</h1><p>Kelola data santri pesantren</p></div>
        <div class="card">
            <div class="card-header"><div class="card-title">Daftar Santri</div><button class="btn btn-primary" onclick="addSantri()">+ Tambah Santri</button></div>
            <div class="table-wrapper"><table><thead><tr><th>NIS</th><th>Nama</th><th>L/P</th><th>Kelas</th><th>Kamar</th><th>Tahun Masuk</th><th>Status</th><th>Aksi</th></tr></thead>
            <tbody id="santri-table">${list.map(s => `<tr><td>${s.nis}</td><td>${s.nama}</td><td>${s.jenis_kelamin}</td><td>${s.kelas}</td><td>${s.kamar}</td><td>${s.tahun_masuk}</td><td>${statusBadge(s.status)}</td><td><button class="btn btn-ghost btn-sm" onclick="editSantri(${s.id})">✏️</button> <button class="btn btn-danger btn-sm" onclick="deleteSantri(${s.id})">🗑️</button></td></tr>`).join('') || '<tr><td colspan="8"><div class="empty-state"><div class="empty-icon">👨‍🎓</div><h3>Belum ada data santri</h3></div></td></tr>'}</tbody></table></div>
        </div>`;
});

function santriForm(s = {}) {
    return `<div class="grid-2">
        ${formField('NIS', 'nis', 'text', s.nis || '')}
        ${formField('Nama Lengkap', 'nama', 'text', s.nama || '')}
        ${formField('Tempat Lahir', 'tempat_lahir', 'text', s.tempat_lahir || '')}
        ${formField('Tanggal Lahir', 'tanggal_lahir', 'date', s.tanggal_lahir ? s.tanggal_lahir.substring(0,10) : '')}
        ${formField('Jenis Kelamin', 'jenis_kelamin', 'text', s.jenis_kelamin || 'L', [{value:'L',label:'Laki-laki'},{value:'P',label:'Perempuan'}])}
        ${formField('Kelas', 'kelas', 'text', s.kelas || '')}
        ${formField('Kamar', 'kamar', 'text', s.kamar || '')}
        ${formField('Tahun Masuk', 'tahun_masuk', 'number', s.tahun_masuk || new Date().getFullYear())}
    </div>
    ${formField('Nama Wali', 'nama_wali', 'text', s.nama_wali || '')}
    <div class="grid-2">
        ${formField('Telepon Wali', 'telepon_wali', 'text', s.telepon_wali || '')}
        ${formField('Status', 'status', 'text', s.status || 'aktif', [{value:'aktif',label:'Aktif'},{value:'alumni',label:'Alumni'},{value:'pindah',label:'Pindah'}])}
    </div>
    ${formField('Alamat', 'alamat', 'text', s.alamat || '')}`;
}

window.addSantri = function() {
    showModal('Tambah Santri', santriForm(), async () => {
        const data = getFormData(document.querySelector('.modal-body'));
        data.tahun_masuk = parseInt(data.tahun_masuk) || 0;
        const res = await api('/santri', { method: 'POST', body: JSON.stringify(data) });
        if (res.success) { showToast('Santri berhasil ditambahkan'); closeModal(); loadCurrentPage(); }
        else showToast(res.message, 'error');
    });
};

window.editSantri = async function(id) {
    const res = await api('/santri/' + id);
    if (!res.success) return;
    showModal('Edit Santri', santriForm(res.data), async () => {
        const data = getFormData(document.querySelector('.modal-body'));
        data.tahun_masuk = parseInt(data.tahun_masuk) || 0;
        const r = await api('/santri/' + id, { method: 'PUT', body: JSON.stringify(data) });
        if (r.success) { showToast('Santri berhasil diupdate'); closeModal(); loadCurrentPage(); }
        else showToast(r.message, 'error');
    });
};

window.deleteSantri = async function(id) {
    if (!confirm('Hapus santri ini?')) return;
    const res = await api('/santri/' + id, { method: 'DELETE' });
    if (res.success) { showToast('Santri berhasil dihapus'); loadCurrentPage(); }
    else showToast(res.message, 'error');
};
