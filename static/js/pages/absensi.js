registerPage('absensi', async function(container) {
    const res = await api('/absensi');
    const list = (res && res.data) || [];
    container.innerHTML = `
        <div class="page-header"><h1>📋 Manajemen Absensi</h1><p>Input dan kelola kehadiran santri</p></div>
        <div class="card">
            <div class="card-header"><div class="card-title">Data Absensi</div><button class="btn btn-primary" onclick="addAbsensi()">+ Input Absensi</button></div>
            <div class="table-wrapper"><table><thead><tr><th>Tanggal</th><th>NIS</th><th>Nama Santri</th><th>Status</th><th>Keterangan</th><th>Aksi</th></tr></thead>
            <tbody>${list.map(a => {
                const statusMap = {hadir:'success',sakit:'warning',izin:'info',alpa:'danger'};
                return `<tr><td>${formatDate(a.tanggal)}</td><td>${a.santri_nis||'-'}</td><td>${a.santri_nama||'-'}</td><td><span class="badge badge-${statusMap[a.status]||'info'}">${a.status}</span></td><td>${a.keterangan||'-'}</td><td><button class="btn btn-ghost btn-sm" onclick="editAbsensi(${a.id})">✏️</button></td></tr>`;
            }).join('') || '<tr><td colspan="6"><div class="empty-state"><h3>Belum ada data absensi</h3></div></td></tr>'}</tbody></table></div>
        </div>`;
});
function absensiForm(a={}) {
    return `<div class="grid-2">${formField('Santri ID','santri_id','number',a.santri_id||0)}${formField('Kelas ID','kelas_id','number',a.kelas_id||0)}${formField('Tanggal','tanggal','date',a.tanggal?a.tanggal.substring(0,10):new Date().toISOString().substring(0,10))}${formField('Status','status','text',a.status||'hadir',[{value:'hadir',label:'Hadir'},{value:'sakit',label:'Sakit'},{value:'izin',label:'Izin'},{value:'alpa',label:'Alpa'}])}${formField('Guru ID','guru_id','number',a.guru_id||0)}</div>${formField('Keterangan','keterangan','text',a.keterangan||'')}`;
}
window.addAbsensi = function() { showModal('Input Absensi', absensiForm(), async () => { const d = getFormData(document.querySelector('.modal-body')); d.santri_id=parseInt(d.santri_id); d.kelas_id=parseInt(d.kelas_id); d.guru_id=parseInt(d.guru_id); const r = await api('/absensi',{method:'POST',body:JSON.stringify(d)}); if(r.success){showToast('Absensi berhasil disimpan');closeModal();loadCurrentPage();}else showToast(r.message,'error'); }); };
window.editAbsensi = async function(id) { showModal('Edit Absensi', absensiForm(), async () => { const d = getFormData(document.querySelector('.modal-body')); d.santri_id=parseInt(d.santri_id); d.kelas_id=parseInt(d.kelas_id); d.guru_id=parseInt(d.guru_id); const r = await api('/absensi/'+id,{method:'PUT',body:JSON.stringify(d)}); if(r.success){showToast('Absensi berhasil diupdate');closeModal();loadCurrentPage();}else showToast(r.message,'error'); }); };
