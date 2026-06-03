registerPage('guru', async function(container) {
    const res = await api('/guru');
    const list = (res && res.data) || [];
    container.innerHTML = `
        <div class="page-header"><h1>👨‍🏫 Data Guru</h1><p>Kelola data guru pesantren</p></div>
        <div class="card">
            <div class="card-header"><div class="card-title">Daftar Guru</div><button class="btn btn-primary" onclick="addGuru()">+ Tambah Guru</button></div>
            <div class="table-wrapper"><table><thead><tr><th>NIP</th><th>Nama</th><th>L/P</th><th>Bidang</th><th>Pendidikan</th><th>Telepon</th><th>Status</th><th>Aksi</th></tr></thead>
            <tbody>${list.map(g => `<tr><td>${g.nip}</td><td>${g.nama_guru}</td><td>${g.jenis_kelamin}</td><td>${g.bidang}</td><td>${g.pendidikan}</td><td>${g.no_telepon}</td><td>${statusBadge(g.status)}</td><td><button class="btn btn-ghost btn-sm" onclick="editGuru(${g.id})">✏️</button> <button class="btn btn-danger btn-sm" onclick="deleteGuru(${g.id})">🗑️</button></td></tr>`).join('') || '<tr><td colspan="8"><div class="empty-state"><h3>Belum ada data guru</h3></div></td></tr>'}</tbody></table></div>
        </div>`;
});
function guruForm(g={}) {
    return `<div class="grid-2">${formField('NIP','nip','text',g.nip||'')}${formField('Nama Lengkap','nama_guru','text',g.nama_guru||'')}${formField('Jenis Kelamin','jenis_kelamin','text',g.jenis_kelamin||'L',[{value:'L',label:'Laki-laki'},{value:'P',label:'Perempuan'}])}${formField('No Telepon','no_telepon','text',g.no_telepon||'')}${formField('Bidang','bidang','text',g.bidang||'')}${formField('Pendidikan','pendidikan','text',g.pendidikan||'')}${formField('Email','email','email',g.email||'')}${formField('Status','status','text',g.status||'aktif',[{value:'aktif',label:'Aktif'},{value:'nonaktif',label:'Non-aktif'}])}</div>${formField('Alamat','alamat','text',g.alamat||'')}`;
}
window.addGuru = function() { showModal('Tambah Guru', guruForm(), async () => { const d = getFormData(document.querySelector('.modal-body')); const r = await api('/guru',{method:'POST',body:JSON.stringify(d)}); if(r.success){showToast('Guru berhasil ditambahkan');closeModal();loadCurrentPage();}else showToast(r.message,'error'); }); };
window.editGuru = async function(id) { const res = await api('/guru/'+id); if(!res.success) return; showModal('Edit Guru', guruForm(res.data), async () => { const d = getFormData(document.querySelector('.modal-body')); const r = await api('/guru/'+id,{method:'PUT',body:JSON.stringify(d)}); if(r.success){showToast('Guru berhasil diupdate');closeModal();loadCurrentPage();}else showToast(r.message,'error'); }); };
window.deleteGuru = async function(id) { if(!confirm('Hapus guru ini?')) return; const r = await api('/guru/'+id,{method:'DELETE'}); if(r.success){showToast('Guru berhasil dihapus');loadCurrentPage();}else showToast(r.message,'error'); };
