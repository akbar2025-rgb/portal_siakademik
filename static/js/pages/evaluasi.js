registerPage('evaluasi', async function(container) {
    const rekapRes = await api('/evaluasi/rekap');
    const rekap = (rekapRes && rekapRes.data) || [];
    const listRes = await api('/evaluasi');
    const list = (listRes && listRes.data) || [];
    container.innerHTML = `
        <div class="page-header"><h1>⭐ Evaluasi Guru</h1><p>Rekapitulasi skor evaluasi guru</p></div>
        <div class="card" style="margin-bottom:24px">
            <div class="card-header"><div class="card-title">📊 Rekap Skor</div></div>
            <div class="table-wrapper"><table><thead><tr><th>Guru</th><th>Bidang</th><th>Jumlah Eval</th><th>Rata-rata</th><th>Predikat</th></tr></thead>
            <tbody>${rekap.map(r => { let p='Belum',b='info'; if(r.jumlah_eval>0){if(r.rata_skor>=85){p='Sangat Baik';b='success';}else if(r.rata_skor>=70){p='Baik';b='gold';}else if(r.rata_skor>=55){p='Cukup';b='warning';}else{p='Kurang';b='danger';}} return `<tr><td><strong>${r.guru_nama}</strong></td><td>${r.bidang}</td><td>${r.jumlah_eval}</td><td><strong>${r.rata_skor.toFixed(1)}</strong></td><td><span class="badge badge-${b}">${p}</span></td></tr>`; }).join('')}</tbody></table></div>
        </div>
        <div class="card">
            <div class="card-header"><div class="card-title">📝 Riwayat</div><button class="btn btn-primary" onclick="addEvaluasi()">+ Tambah</button></div>
            <div class="table-wrapper"><table><thead><tr><th>Tanggal</th><th>Guru</th><th>Skor</th><th>Komentar</th></tr></thead>
            <tbody>${list.map(e => `<tr><td>${formatDate(e.tanggal_evaluasi)}</td><td>${e.guru_nama||'-'}</td><td><strong>${e.skor_penilaian}</strong>/100</td><td>${e.komentar||'-'}</td></tr>`).join('')}</tbody></table></div>
        </div>`;
});

window.addEvaluasi = async function() {
    // Fetch guru list for dropdown
    const guruRes = await api('/guru');
    const guruList = (guruRes && guruRes.data) || [];
    const guruOpts = guruList.map(g => ({value: g.id, label: g.nama_guru + ' — ' + g.bidang}));

    const body = `${formField('Pilih Guru', 'guru_id', 'text', '', guruOpts)}${formField('Skor Penilaian (0-100)', 'skor_penilaian', 'number', '')}${formField('Komentar', 'komentar', 'text', '')}`;
    showModal('Tambah Evaluasi Guru', body, async () => {
        const d = getFormData(document.querySelector('.modal-body'));
        d.guru_id = parseInt(d.guru_id);
        d.skor_penilaian = parseInt(d.skor_penilaian);
        if (!d.guru_id) { showToast('Pilih guru terlebih dahulu', 'error'); return; }
        if (d.skor_penilaian < 0 || d.skor_penilaian > 100) { showToast('Skor harus 0-100', 'error'); return; }
        const r = await api('/evaluasi', {method:'POST', body:JSON.stringify(d)});
        if (r.success) { showToast('Evaluasi disimpan'); closeModal(); loadCurrentPage(); }
        else showToast(r.message, 'error');
    });
};
