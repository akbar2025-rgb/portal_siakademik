registerPage('dashboard', async function(container) {
    const res = await api('/dashboard/stats');
    if (!res || !res.success) { container.innerHTML = '<p>Gagal memuat data</p>'; return; }
    const d = res.data;
    const user = getUser();
    const nilaiRows = (d.recent_nilai || []).map(n => `<tr><td>${n.santri_nama||'-'}</td><td>${n.mapel_nama||'-'}</td><td><strong>${n.nilai_akhir.toFixed(1)}</strong></td><td>${nilaiHurufBadge(n.nilai_huruf)}</td></tr>`).join('');

    container.innerHTML = `
        <div class="page-header">
            <h1>Assalamu'alaikum, ${user.nama} 👋</h1>
            <p>Selamat datang di Portal Akademik Pesantren</p>
        </div>
        <div class="stats-grid">
            <div class="stat-card primary"><div class="stat-icon">👨‍🎓</div><div class="stat-value">${d.total_santri}</div><div class="stat-label">Total Santri Aktif</div></div>
            <div class="stat-card gold"><div class="stat-icon">👨‍🏫</div><div class="stat-value">${d.total_guru}</div><div class="stat-label">Total Guru</div></div>
            <div class="stat-card info"><div class="stat-icon">🏫</div><div class="stat-value">${d.total_kelas}</div><div class="stat-label">Total Kelas</div></div>
            <div class="stat-card danger"><div class="stat-icon">📚</div><div class="stat-value">${d.total_mapel}</div><div class="stat-label">Mata Pelajaran</div></div>
        </div>
        <div class="grid-2">
            <div class="card">
                <div class="card-header"><div class="card-title">📋 Rekap Absensi</div></div>
                <div style="text-align:center;padding:20px">
                    <div class="stat-value" style="color:var(--accent-primary-light)">${d.absensi_hadir}</div>
                    <div class="stat-label">Hadir dari ${d.absensi_total} total</div>
                    <div style="margin-top:12px;height:8px;background:var(--bg-glass);border-radius:4px;overflow:hidden">
                        <div style="height:100%;width:${d.absensi_total > 0 ? Math.round(d.absensi_hadir/d.absensi_total*100) : 0}%;background:linear-gradient(90deg,var(--accent-primary),var(--accent-primary-light));border-radius:4px;transition:width .5s"></div>
                    </div>
                </div>
            </div>
            <div class="card">
                <div class="card-header"><div class="card-title">📝 Nilai Terbaru</div></div>
                ${nilaiRows ? `<div class="table-wrapper"><table><thead><tr><th>Santri</th><th>Mapel</th><th>Akhir</th><th>Huruf</th></tr></thead><tbody>${nilaiRows}</tbody></table></div>` : '<div class="empty-state"><div class="empty-icon">📝</div><h3>Belum ada data</h3></div>'}
            </div>
        </div>`;
});
