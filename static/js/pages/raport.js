registerPage('raport', async function(container) {
    const user = getUser();
    const isWali = user.role === 'wali';
    let html = `<div class="page-header"><h1>📄 Raport Digital</h1><p>${isWali ? 'Lihat raport anak Anda' : 'Generate dan kelola raport santri'}</p></div>`;

    if (!isWali) {
        const res = await api('/raport');
        const list = (res && res.data) || [];
        html += `<div class="card" style="margin-bottom:24px">
            <div class="card-header"><div class="card-title">Generate Raport</div></div>
            <div class="modal-body"><div class="grid-3">${formField('Santri ID','gen_santri_id','number','')}${formField('Semester','gen_semester','number',1)}${formField('Tahun Ajaran','gen_tahun','text','2024/2025')}</div>${formField('Catatan Wali Kelas','gen_catatan','text','')}<button class="btn btn-gold" onclick="generateRaport()">📄 Generate Raport</button></div></div>`;
        html += `<div class="card"><div class="card-header"><div class="card-title">Daftar Raport</div></div>
            <div class="table-wrapper"><table><thead><tr><th>Santri</th><th>NIS</th><th>Semester</th><th>Tahun</th><th>Rata-rata</th><th>Status</th><th>Aksi</th></tr></thead>
            <tbody>${list.map(r => `<tr><td>${r.santri_nama||'-'}</td><td>${r.santri_nis||'-'}</td><td>${r.semester}</td><td>${r.tahun_ajaran}</td><td><strong>${r.rata_rata.toFixed(1)}</strong></td><td>${statusBadge(r.status)}</td><td><button class="btn btn-ghost btn-sm" onclick="viewRaport(${r.id})">👁️</button></td></tr>`).join('') || '<tr><td colspan="7"><div class="empty-state"><h3>Belum ada raport</h3></div></td></tr>'}</tbody></table></div></div>`;
    } else {
        const santriRes = await api('/raport/santri/' + user.ref_id);
        html += `<p style="color:var(--text-muted);margin-bottom:16px">Menampilkan raport untuk anak Anda</p>`;
        const list = (santriRes && santriRes.data) || [];
        if (list.length === 0) html += `<div class="card"><div class="empty-state"><div class="empty-icon">📄</div><h3>Raport belum tersedia</h3><p>Raport belum dirilis oleh pihak pesantren</p></div></div>`;
        else html += list.map(r => `<div class="card" style="margin-bottom:16px"><div class="card-header"><div class="card-title">Semester ${r.semester} - ${r.tahun_ajaran}</div><button class="btn btn-gold btn-sm" onclick="viewRaport(${r.id})">👁️ Lihat Detail</button></div><p>Rata-rata: <strong>${r.rata_rata.toFixed(1)}</strong> | ${statusBadge(r.status)}</p></div>`).join('');
    }
    container.innerHTML = html;
});

window.generateRaport = async function() {
    const d = { santri_id: parseInt(document.querySelector('[name=gen_santri_id]').value), semester: parseInt(document.querySelector('[name=gen_semester]').value), tahun_ajaran: document.querySelector('[name=gen_tahun]').value, catatan_wali_kelas: document.querySelector('[name=gen_catatan]').value };
    const r = await api('/raport/generate', { method: 'POST', body: JSON.stringify(d) });
    if (r.success) { showToast('Raport berhasil digenerate'); loadCurrentPage(); } else showToast(r.message, 'error');
};

window.viewRaport = async function(id) {
    const res = await api('/raport/' + id);
    if (!res || !res.success) { showToast('Gagal memuat raport', 'error'); return; }
    const d = res.data;
    const nilaiRows = (d.nilai || []).map(n => `<tr><td>${n.mapel_kode}</td><td>${n.mapel_nama}</td><td>${n.kkm}</td><td>${n.tugas.toFixed(0)}</td><td>${n.uts.toFixed(0)}</td><td>${n.uas.toFixed(0)}</td><td><strong>${n.nilai_akhir.toFixed(1)}</strong></td><td>${nilaiHurufBadge(n.nilai_huruf)}</td></tr>`).join('');
    const abs = d.absensi || {};
    const body = `
        <div style="text-align:center;margin-bottom:16px"><h3>RAPORT DIGITAL</h3><p style="color:var(--text-muted)">Pondok Pesantren</p></div>
        <div class="grid-2" style="margin-bottom:16px"><div><strong>Nama:</strong> ${d.santri.nama}<br><strong>NIS:</strong> ${d.santri.nis}</div><div><strong>Kelas:</strong> ${d.kelas||d.santri.kelas}<br><strong>Semester:</strong> ${d.raport.semester}</div></div>
        <table><thead><tr><th>Kode</th><th>Mapel</th><th>KKM</th><th>Tugas</th><th>UTS</th><th>UAS</th><th>Akhir</th><th>Huruf</th></tr></thead><tbody>${nilaiRows}</tbody></table>
        <div class="grid-2" style="margin-top:16px"><div><strong>Rata-rata:</strong> ${d.raport.rata_rata.toFixed(1)}</div><div><strong>Kehadiran:</strong> H:${abs.hadir||0} S:${abs.sakit||0} I:${abs.izin||0} A:${abs.alpa||0}</div></div>
        ${d.raport.catatan_wali_kelas ? `<p style="margin-top:12px"><strong>Catatan:</strong> ${d.raport.catatan_wali_kelas}</p>` : ''}
        <button class="btn btn-gold btn-block" style="margin-top:16px" onclick="window.print()">🖨️ Cetak Raport</button>`;
    showModal('📄 Raport - ' + d.santri.nama, body, null);
    const saveBtn = document.getElementById('modal-save-btn');
    if (saveBtn) saveBtn.style.display = 'none';
};
