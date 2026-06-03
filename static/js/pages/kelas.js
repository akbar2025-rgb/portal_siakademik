registerPage('kelas', async function(container) {
    const res = await api('/kelas');
    const list = (res && res.data) || [];
    container.innerHTML = `
        <div class="page-header"><h1>🏫 Kelas & Ruangan</h1><p>Kelola data kelas pesantren</p></div>
        <div class="card">
            <div class="card-header"><div class="card-title">Daftar Kelas</div><button class="btn btn-primary" onclick="addKelas()">+ Tambah Kelas</button></div>
            <div class="table-wrapper"><table><thead><tr><th>Nama Kelas</th><th>Tingkat</th><th>Tahun Ajaran</th><th>Wali Kelas</th><th>Aksi</th></tr></thead>
            <tbody>${list.map(k => `<tr><td><strong>${k.nama_kelas}</strong></td><td>${k.tingkat}</td><td>${k.tahun_ajaran}</td><td>${k.wali_kelas_nama||'-'}</td><td><button class="btn btn-ghost btn-sm" onclick="editKelas(${k.id})">✏️</button> <button class="btn btn-danger btn-sm" onclick="deleteKelas(${k.id})">🗑️</button></td></tr>`).join('') || '<tr><td colspan="5"><div class="empty-state"><h3>Belum ada data kelas</h3></div></td></tr>'}</tbody></table></div>
        </div>`;
});
function kelasForm(k={}) {
    return `<div class="grid-2">${formField('Nama Kelas','nama_kelas','text',k.nama_kelas||'')}${formField('Tingkat','tingkat','text',k.tingkat||'')}${formField('Tahun Ajaran','tahun_ajaran','text',k.tahun_ajaran||'2024/2025')}${formField('Wali Kelas ID (Guru)','wali_kelas_id','number',k.wali_kelas_id||0)}</div>`;
}
window.addKelas = function() { showModal('Tambah Kelas', kelasForm(), async () => { const d = getFormData(document.querySelector('.modal-body')); d.wali_kelas_id=parseInt(d.wali_kelas_id)||0; const r = await api('/kelas',{method:'POST',body:JSON.stringify(d)}); if(r.success){showToast('Kelas berhasil ditambahkan');closeModal();loadCurrentPage();}else showToast(r.message,'error'); }); };
window.editKelas = async function(id) { const res = await api('/kelas/'+id); if(!res.success) return; showModal('Edit Kelas', kelasForm(res.data), async () => { const d = getFormData(document.querySelector('.modal-body')); d.wali_kelas_id=parseInt(d.wali_kelas_id)||0; const r = await api('/kelas/'+id,{method:'PUT',body:JSON.stringify(d)}); if(r.success){showToast('Kelas berhasil diupdate');closeModal();loadCurrentPage();}else showToast(r.message,'error'); }); };
window.deleteKelas = async function(id) { if(!confirm('Hapus kelas ini?')) return; const r = await api('/kelas/'+id,{method:'DELETE'}); if(r.success){showToast('Kelas berhasil dihapus');loadCurrentPage();}else showToast(r.message,'error'); };
