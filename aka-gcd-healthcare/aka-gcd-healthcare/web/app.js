(() => {
  'use strict';

  const state = {
    lastResult: null,
    scenarios: [],
    chartHitPoints: [],
  };

  const els = {
    activeDatasetName: document.getElementById('activeDatasetName'),
    activeDatasetStats: document.getElementById('activeDatasetStats'),
    benchmarkForm: document.getElementById('benchmarkForm'),
    btnRunBenchmark: document.getElementById('btnRunBenchmark'),
    btnExportCSV: document.getElementById('btnExportCSV'),
    btnExportPNG: document.getElementById('btnExportPNG'),
    scenarioSelect: document.getElementById('scenarioSelect'),
    scenarioDesc: document.getElementById('scenarioDesc'),
    inputSizesField: document.getElementById('inputSizesField'),
    trialsInput: document.getElementById('trialsInput'),
    statusBanner: document.getElementById('statusBanner'),

    kpiComplexity: document.getElementById('kpiComplexity'),
    kpiScenarioLabel: document.getElementById('kpiScenarioLabel'),
    kpiFaster: document.getElementById('kpiFaster'),
    kpiSpeedup: document.getElementById('kpiSpeedup'),
    kpiMaxN: document.getElementById('kpiMaxN'),
    kpiTrials: document.getElementById('kpiTrials'),
    kpiObservation: document.getElementById('kpiObservation'),

    chartMetric: document.getElementById('chartMetric'),
    chartScale: document.getElementById('chartScale'),
    chartUnit: document.getElementById('chartUnit'),
    canvas: document.getElementById('runtimeChart'),
    tooltip: document.getElementById('chartTooltip'),

    benchmarkTableBody: document.getElementById('benchmarkTableBody'),
    sampleTableBody: document.getElementById('sampleTableBody'),

    simplifyForm: document.getElementById('simplifyForm'),
    calcDosage: document.getElementById('calcDosage'),
    calcFreq: document.getElementById('calcFreq'),
    simplifyOutput: document.getElementById('simplifyOutput'),

    uploadForm: document.getElementById('uploadForm'),
    csvFileInput: document.getElementById('csvFileInput'),
    btnResetCSV: document.getElementById('btnResetCSV'),
    uploadStatus: document.getElementById('uploadStatus'),
  };

  function setStatus(text, type = '') {
    els.statusBanner.className = 'status-banner' + (type ? ` is-${type}` : '');
    els.statusBanner.textContent = text;
  }

  function formatDuration(ns, forcedUnit = 'auto') {
    if (ns === null || ns === undefined || Number.isNaN(ns)) return '—';
    if (forcedUnit === 'ns') return `${ns.toLocaleString('id-ID', { maximumFractionDigits: 2 })} ns`;
    if (forcedUnit === 'us') return `${(ns / 1000).toLocaleString('id-ID', { maximumFractionDigits: 3 })} µs`;
    if (forcedUnit === 'ms') return `${(ns / 1e6).toLocaleString('id-ID', { maximumFractionDigits: 4 })} ms`;

    if (ns >= 1e6) return `${(ns / 1e6).toLocaleString('id-ID', { maximumFractionDigits: 3 })} ms`;
    if (ns >= 1e3) return `${(ns / 1e3).toLocaleString('id-ID', { maximumFractionDigits: 2 })} µs`;
    return `${ns.toLocaleString('id-ID', { maximumFractionDigits: 2 })} ns`;
  }

  function convertNsToUnit(ns, unit) {
    if (unit === 'ms') return ns / 1e6;
    if (unit === 'us') return ns / 1e3;
    return ns;
  }

  function pickDisplayUnit(maxNs, forcedUnit) {
    if (forcedUnit !== 'auto') return forcedUnit;
    if (maxNs >= 1e6) return 'ms';
    if (maxNs >= 1e3) return 'us';
    return 'ns';
  }

  function unitLabel(unit) {
    if (unit === 'ms') return 'ms';
    if (unit === 'us') return 'µs';
    return 'ns';
  }

  function escapeHtml(str) {
    return String(str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  function updateDatasetHeader(info) {
    if (!info || !info.total_records) {
      els.activeDatasetName.textContent = 'Generator Sintetis';
      els.activeDatasetStats.textContent = 'Belum ada CSV lokal dimuat';
      return;
    }
    els.activeDatasetName.textContent = info.name;
    els.activeDatasetStats.textContent = `${info.total_records.toLocaleString('id-ID')} baris · format: ${info.format}`;
  }

  async function loadInitialInfo() {
    try {
      const res = await fetch('/api/info');
      const data = await res.json();
      state.scenarios = data.scenarios || [];
      updateDatasetHeader(data.active_dataset);
      updateScenarioDescription();
    } catch (err) {
      setStatus(`Gagal memuat metadata server: ${err.message}`, 'error');
    }
  }

  function updateScenarioDescription() {
    const selected = els.scenarioSelect.value;
    const found = state.scenarios.find((s) => s.id === selected);
    if (found) {
      els.scenarioDesc.textContent = `${found.description} (${found.complexity})`;
    }
  }

  function parseInputSizes(raw) {
    const parts = raw
      .split(/[\s,;]+/)
      .map((s) => s.trim())
      .filter(Boolean);
    const nums = parts.map((p) => Number(p));
    if (nums.length === 0 || nums.some((n) => !Number.isInteger(n) || n <= 0)) {
      throw new Error('Input size harus berupa bilangan bulat positif yang dipisahkan koma (misal: 1, 10, 100, 1000).');
    }
    return nums;
  }

  async function runBenchmark() {
    let inputSizes;
    try {
      inputSizes = parseInputSizes(els.inputSizesField.value);
    } catch (err) {
      setStatus(err.message, 'error');
      return;
    }

    const mode = els.benchmarkForm.querySelector('input[name="mode"]:checked')?.value || 'both';
    const scenario = els.scenarioSelect.value;
    const trials = Math.max(1, Math.min(30, parseInt(els.trialsInput.value, 10) || 5));

    els.btnRunBenchmark.disabled = true;
    setStatus(`Menjalankan benchmark (${mode}, skenario: ${scenario}, ${inputSizes.length} titik input size)...`, 'running');

    try {
      const res = await fetch('/api/benchmark', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          mode,
          scenario,
          input_sizes: inputSizes,
          trials,
          seed: 97,
        }),
      });
      const data = await res.json();
      if (!res.ok) {
        throw new Error(data.error || 'Benchmark gagal dijalankan');
      }

      state.lastResult = data;
      renderSummary(data.summary);
      renderBenchmarkTable(data.points);
      renderSamplesTable(data.sample_outputs);
      drawChart();

      els.btnExportCSV.disabled = false;
      els.btnExportPNG.disabled = false;
      setStatus(
        `Benchmark selesai (${data.summary.executed_at}) — ${data.points.length} ukuran input diuji dengan ${data.summary.trials} trials (median).`,
        'success'
      );
    } catch (err) {
      setStatus(`Error: ${err.message}`, 'error');
    } finally {
      els.btnRunBenchmark.disabled = false;
    }
  }

  function renderSummary(summary) {
    els.kpiComplexity.textContent = summary.theoretical_complexity;
    els.kpiScenarioLabel.textContent = `Skenario: ${summary.scenario} · Mode: ${summary.mode}`;
    els.kpiFaster.textContent = summary.faster_algorithm;
    els.kpiSpeedup.textContent =
      summary.avg_speedup_factor > 0
        ? `Rasio rata-rata Rekursif / Iteratif: ${summary.avg_speedup_factor.toFixed(2)}×`
        : 'Aktifkan mode perbandingan untuk rasio speedup';
    els.kpiMaxN.textContent = `n = ${summary.max_input_size.toLocaleString('id-ID')}`;
    els.kpiTrials.textContent = `${summary.total_points} titik uji · ${summary.trials} trials/titik`;
    els.kpiObservation.textContent = summary.observation_indonesian;
  }

  function renderBenchmarkTable(points) {
    if (!points || points.length === 0) {
      els.benchmarkTableBody.innerHTML = '<tr><td colspan="8" class="empty-cell">Tidak ada data.</td></tr>';
      return;
    }

    const rowsHtml = points
      .map((p) => {
        const itrTotal = p.iterative ? formatDuration(p.iterative.median_ns) : '—';
        const itrPerRec = p.iterative ? `${p.iterative.avg_per_record_ns.toFixed(2)} ns` : '—';
        const recTotal = p.recursive ? formatDuration(p.recursive.median_ns) : '—';
        const recPerRec = p.recursive ? `${p.recursive.avg_per_record_ns.toFixed(2)} ns` : '—';

        let ratioBadge = '—';
        if (p.speedup_rec_vs_itr) {
          const r = p.speedup_rec_vs_itr;
          const cls = r >= 1.08 ? 'pill-fast' : r <= 0.92 ? 'pill-slow' : 'pill-neutral';
          ratioBadge = `<span class="pill-ratio ${cls}">${r.toFixed(2)}×</span>`;
        }

        return `
          <tr>
            <td class="mono"><strong>${p.input_size.toLocaleString('id-ID')}</strong></td>
            <td class="num">${itrTotal}</td>
            <td class="num">${itrPerRec}</td>
            <td class="num">${recTotal}</td>
            <td class="num">${recPerRec}</td>
            <td class="num">${p.avg_modulo_steps.toFixed(2)}</td>
            <td class="num">${p.max_modulo_steps}</td>
            <td class="num">${ratioBadge}</td>
          </tr>
        `;
      })
      .join('');

    els.benchmarkTableBody.innerHTML = rowsHtml;
  }

  function renderSamplesTable(samples) {
    if (!samples || samples.length === 0) {
      els.sampleTableBody.innerHTML = '<tr><td colspan="5" class="empty-cell">Tidak ada sampel.</td></tr>';
      return;
    }

    els.sampleTableBody.innerHTML = samples
      .map((item) => {
        const rec = item.record;
        const res = item.result;
        return `
          <tr>
            <td>
              <strong>${escapeHtml(rec.medication)}</strong><br />
              <span style="color:#64748b;font-size:0.77rem;">${escapeHtml(rec.medical_condition)}</span>
            </td>
            <td class="num">${rec.dosage.toLocaleString('id-ID')} : ${rec.frequency.toLocaleString('id-ID')}</td>
            <td class="num">${Number(res.gcd).toLocaleString('id-ID')}</td>
            <td class="num"><strong>${escapeHtml(res.simplified_ratio)}</strong></td>
            <td class="num">${res.steps}</td>
          </tr>
        `;
      })
      .join('');
  }

  // ==========================================================
  // Interactive High-DPI Canvas Line Chart (Zero Dependencies)
  // ==========================================================
  function getMetricValueNs(stats, metric) {
    if (!stats) return null;
    return metric === 'per_record' ? stats.avg_per_record_ns : stats.median_ns;
  }

  function drawChart(targetCanvas = els.canvas, exportMode = false) {
    const data = state.lastResult;
    const ctx = targetCanvas.getContext('2d');
    const dpr = exportMode ? 2 : window.devicePixelRatio || 1;
    const cssWidth = exportMode ? 1040 : targetCanvas.clientWidth || 900;
    const cssHeight = exportMode ? 480 : targetCanvas.clientHeight || 390;

    targetCanvas.width = Math.round(cssWidth * dpr);
    targetCanvas.height = Math.round(cssHeight * dpr);
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);

    // Background
    ctx.fillStyle = '#ffffff';
    ctx.fillRect(0, 0, cssWidth, cssHeight);

    if (!data || !data.points || data.points.length === 0) {
      ctx.fillStyle = '#64748b';
      ctx.font = '14px -apple-system, BlinkMacSystemFont, sans-serif';
      ctx.textAlign = 'center';
      ctx.fillText('Jalankan benchmark untuk menampilkan grafik perbandingan running time.', cssWidth / 2, cssHeight / 2);
      return;
    }

    const metric = els.chartMetric.value;
    const scale = els.chartScale.value;
    const forcedUnit = metric === 'per_record' ? 'ns' : els.chartUnit.value;
    const points = data.points;

    const allNs = [];
    for (const p of points) {
      const iv = getMetricValueNs(p.iterative, metric);
      const rv = getMetricValueNs(p.recursive, metric);
      if (iv !== null) allNs.push(iv);
      if (rv !== null) allNs.push(rv);
    }

    const maxNs = Math.max(...allNs, 1);
    const minPosNs = Math.min(...allNs.filter((v) => v > 0), 1);
    const unit = pickDisplayUnit(maxNs, forcedUnit);

    const pad = {
      top: exportMode ? 62 : 24,
      right: 28,
      bottom: 56,
      left: 78,
    };
    const plotW = cssWidth - pad.left - pad.right;
    const plotH = cssHeight - pad.top - pad.bottom;

    if (exportMode) {
      ctx.fillStyle = '#0f172a';
      ctx.font = 'bold 16px -apple-system, BlinkMacSystemFont, sans-serif';
      ctx.textAlign = 'left';
      ctx.fillText(
        `Perbandingan Running Time Euclidean GCD — Skenario: ${data.summary.scenario.toUpperCase()} (${data.summary.theoretical_complexity})`,
        pad.left,
        28
      );
      ctx.font = '12px -apple-system, BlinkMacSystemFont, sans-serif';
      ctx.fillStyle = '#0d9488';
      ctx.fillText('● Iteratif (Ruang O(1))', pad.left, 48);
      ctx.fillStyle = '#4f46e5';
      ctx.fillText('● Rekursif (Call Stack O(log(min(a,b))))', pad.left + 170, 48);
    }

    // Y range calculation
    let yMin, yMax;
    if (scale === 'log') {
      const minU = Math.max(convertNsToUnit(minPosNs, unit), 1e-4);
      const maxU = Math.max(convertNsToUnit(maxNs, unit), minU * 10);
      yMin = Math.floor(Math.log10(minU));
      yMax = Math.ceil(Math.log10(maxU));
      if (yMax === yMin) yMax = yMin + 1;
    } else {
      yMin = 0;
      yMax = convertNsToUnit(maxNs, unit) * 1.12;
      if (yMax <= 0) yMax = 1;
    }

    const xForIndex = (idx) => {
      if (points.length === 1) return pad.left + plotW / 2;
      return pad.left + (idx / (points.length - 1)) * plotW;
    };

    const yForNs = (ns) => {
      const valU = convertNsToUnit(ns, unit);
      if (scale === 'log') {
        const logV = Math.log10(Math.max(valU, Math.pow(10, yMin)));
        const frac = (logV - yMin) / (yMax - yMin);
        return pad.top + plotH - frac * plotH;
      }
      const frac = valU / yMax;
      return pad.top + plotH - frac * plotH;
    };

    // Grid & Y Axis
    ctx.strokeStyle = '#e2e8f0';
    ctx.lineWidth = 1;
    ctx.fillStyle = '#475569';
    ctx.font = '11px ui-monospace, SFMono-Regular, Menlo, monospace';
    ctx.textAlign = 'right';
    ctx.textBaseline = 'middle';

    const yTicks = scale === 'log' ? yMax - yMin : 5;
    for (let i = 0; i <= yTicks; i++) {
      let y, label;
      if (scale === 'log') {
        const exp = yMin + i;
        const frac = i / yTicks;
        y = pad.top + plotH - frac * plotH;
        const val = Math.pow(10, exp);
        label = val >= 1 ? val.toLocaleString('id-ID') : val.toString();
      } else {
        const frac = i / yTicks;
        y = pad.top + plotH - frac * plotH;
        const val = yMax * frac;
        label = val >= 100 ? Math.round(val).toLocaleString('id-ID') : val.toFixed(val < 10 ? 2 : 1);
      }

      ctx.beginPath();
      ctx.moveTo(pad.left, y);
      ctx.lineTo(pad.left + plotW, y);
      ctx.stroke();

      ctx.fillText(`${label} ${unitLabel(unit)}`, pad.left - 8, y);
    }

    // X Axis ticks & vertical faint grid
    ctx.textAlign = 'center';
    ctx.textBaseline = 'top';
    points.forEach((p, idx) => {
      const x = xForIndex(idx);
      ctx.strokeStyle = '#f1f5f9';
      ctx.beginPath();
      ctx.moveTo(x, pad.top);
      ctx.lineTo(x, pad.top + plotH);
      ctx.stroke();

      ctx.fillStyle = '#334155';
      ctx.fillText(p.input_size.toLocaleString('id-ID'), x, pad.top + plotH + 10);
    });

    // Axes lines
    ctx.strokeStyle = '#94a3b8';
    ctx.lineWidth = 1.25;
    ctx.beginPath();
    ctx.moveTo(pad.left, pad.top);
    ctx.lineTo(pad.left, pad.top + plotH);
    ctx.lineTo(pad.left + plotW, pad.top + plotH);
    ctx.stroke();

    // Axis titles
    ctx.fillStyle = '#334155';
    ctx.font = 'bold 12px -apple-system, BlinkMacSystemFont, sans-serif';
    ctx.textAlign = 'center';
    ctx.fillText('Input Size (n rekam medis)', pad.left + plotW / 2, cssHeight - 16);

    ctx.save();
    ctx.translate(18, pad.top + plotH / 2);
    ctx.rotate(-Math.PI / 2);
    const yTitle =
      metric === 'per_record'
        ? `Rata-rata Waktu per Record (${unitLabel(unit)})`
        : `Running Time Median (${unitLabel(unit)})${scale === 'log' ? ' [Log10]' : ''}`;
    ctx.fillText(yTitle, 0, 0);
    ctx.restore();

    // Helper to draw a series
    const drawSeries = (getter, color, dash = []) => {
      const coords = [];
      points.forEach((p, idx) => {
        const val = getter(p);
        if (val !== null) {
          coords.push({ x: xForIndex(idx), y: yForNs(val), point: p, val });
        }
      });
      if (coords.length === 0) return;

      ctx.save();
      ctx.strokeStyle = color;
      ctx.lineWidth = 2.6;
      ctx.setLineDash(dash);
      ctx.beginPath();
      coords.forEach((c, i) => {
        if (i === 0) ctx.moveTo(c.x, c.y);
        else ctx.lineTo(c.x, c.y);
      });
      ctx.stroke();
      ctx.restore();

      coords.forEach((c) => {
        ctx.fillStyle = '#ffffff';
        ctx.strokeStyle = color;
        ctx.lineWidth = 2.4;
        ctx.beginPath();
        ctx.arc(c.x, c.y, 4.5, 0, Math.PI * 2);
        ctx.fill();
        ctx.stroke();
      });
    };

    drawSeries((p) => getMetricValueNs(p.iterative, metric), '#0d9488');
    drawSeries((p) => getMetricValueNs(p.recursive, metric), '#4f46e5');

    if (!exportMode) {
      state.chartHitPoints = points.map((p, idx) => ({
        x: xForIndex(idx),
        point: p,
        iterY: p.iterative ? yForNs(getMetricValueNs(p.iterative, metric)) : null,
        recY: p.recursive ? yForNs(getMetricValueNs(p.recursive, metric)) : null,
      }));
    }
  }

  function handleCanvasMove(evt) {
    if (!state.chartHitPoints.length) return;
    const rect = els.canvas.getBoundingClientRect();
    const mx = evt.clientX - rect.left;
    const my = evt.clientY - rect.top;

    let nearest = null;
    let bestDist = Infinity;
    for (const hp of state.chartHitPoints) {
      const dist = Math.abs(mx - hp.x);
      if (dist < bestDist) {
        bestDist = dist;
        nearest = hp;
      }
    }

    if (!nearest || bestDist > 42) {
      els.tooltip.hidden = true;
      return;
    }

    const p = nearest.point;
    const lines = [`<strong>Input Size: n = ${p.input_size.toLocaleString('id-ID')}</strong>`];
    if (p.iterative) {
      lines.push(
        `<span style="color:#5eead4;">● Iteratif:</span> ${formatDuration(p.iterative.median_ns)} (${p.iterative.avg_per_record_ns.toFixed(2)} ns/rec)`
      );
    }
    if (p.recursive) {
      lines.push(
        `<span style="color:#a5b4fc;">● Rekursif:</span> ${formatDuration(p.recursive.median_ns)} (${p.recursive.avg_per_record_ns.toFixed(2)} ns/rec)`
      );
    }
    if (p.speedup_rec_vs_itr) {
      lines.push(`Rasio (Rek / Itr): <strong>${p.speedup_rec_vs_itr.toFixed(2)}×</strong>`);
    }
    lines.push(`Rata-rata langkah modulo: <strong>${p.avg_modulo_steps.toFixed(2)}</strong> (maks ${p.max_modulo_steps})`);

    els.tooltip.innerHTML = lines.join('<br />');
    els.tooltip.hidden = false;

    const tipW = els.tooltip.offsetWidth || 220;
    const left = mx + 16 + tipW > rect.width ? Math.max(8, mx - tipW - 14) : mx + 16;
    const top = Math.max(8, Math.min(rect.height - 95, my - 20));
    els.tooltip.style.left = `${left}px`;
    els.tooltip.style.top = `${top}px`;
  }

  function exportCSV() {
    if (!state.lastResult) return;
    const header = [
      'input_size',
      'iterative_median_ns',
      'iterative_avg_per_record_ns',
      'recursive_median_ns',
      'recursive_avg_per_record_ns',
      'avg_modulo_steps',
      'max_modulo_steps',
      'speedup_rec_vs_itr',
    ];
    const rows = state.lastResult.points.map((p) => [
      p.input_size,
      p.iterative ? p.iterative.median_ns : '',
      p.iterative ? p.iterative.avg_per_record_ns : '',
      p.recursive ? p.recursive.median_ns : '',
      p.recursive ? p.recursive.avg_per_record_ns : '',
      p.avg_modulo_steps,
      p.max_modulo_steps,
      p.speedup_rec_vs_itr || '',
    ]);

    const csv = [header.join(','), ...rows.map((r) => r.join(','))].join('\n');
    const blob = new Blob([csv], { type: 'text/csv;charset=utf-8;' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `benchmark-gcd-${state.lastResult.summary.scenario}.csv`;
    a.click();
    URL.revokeObjectURL(url);
  }

  function exportPNG() {
    if (!state.lastResult) return;
    const offscreen = document.createElement('canvas');
    drawChart(offscreen, true);
    const a = document.createElement('a');
    a.href = offscreen.toDataURL('image/png');
    a.download = `grafik-gcd-${state.lastResult.summary.scenario}.png`;
    a.click();
  }

  async function handleSimplify(evt) {
    evt.preventDefault();
    const dosage = Number(els.calcDosage.value.trim());
    const frequency = Number(els.calcFreq.value.trim());

    // Catatan: untuk bilangan 64-bit besar (mis. Fib(92)), gunakan parser string JSON manual agar tidak hilang presisi JS Number
    const rawD = els.calcDosage.value.trim();
    const rawF = els.calcFreq.value.trim();
    if (!/^-?\d+$/.test(rawD) || !/^-?\d+$/.test(rawF)) {
      els.simplifyOutput.hidden = false;
      els.simplifyOutput.innerHTML = '<span style="color:#be123c;">Masukkan bilangan bulat valid untuk dosis dan frekuensi.</span>';
      return;
    }
    void dosage;
    void frequency;

    try {
      const payload = `{"dosage":${rawD},"frequency":${rawF},"method":"both"}`;
      const res = await fetch('/api/simplify', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: payload,
      });
      const data = await res.json();
      if (!res.ok) throw new Error(data.error || 'Gagal menghitung FPB');

      const itr = data.iterative;
      const rec = data.recursive;
      const noteHtml = itr.note ? `<p class="field-hint" style="margin-top:0.5rem;">Catatan: ${escapeHtml(itr.note)}</p>` : '';

      els.simplifyOutput.hidden = false;
      els.simplifyOutput.innerHTML = `
        <div>
          <strong>Status Konsistensi:</strong>
          ${data.consistent ? '<span class="pill-ratio pill-fast">Identik (Iteratif == Rekursif)</span>' : '<span class="pill-ratio pill-slow">Berbeda</span>'}
        </div>
        <div class="simplify-grid">
          <div class="simplify-box">
            <strong>Iteratif (O(1) ruang)</strong>
            <div>FPB: <code class="mono">${itr.gcd}</code></div>
            <div>Rasio: <code class="mono"><strong>${escapeHtml(itr.simplified_ratio)}</strong></code></div>
            <div>Langkah modulo: <code class="mono">${itr.steps}</code></div>
          </div>
          <div class="simplify-box">
            <strong>Rekursif (Call Stack)</strong>
            <div>FPB: <code class="mono">${rec.gcd}</code></div>
            <div>Rasio: <code class="mono"><strong>${escapeHtml(rec.simplified_ratio)}</strong></code></div>
            <div>Kedalaman rekursi: <code class="mono">${rec.steps}</code></div>
          </div>
        </div>
        ${noteHtml}
      `;
    } catch (err) {
      els.simplifyOutput.hidden = false;
      els.simplifyOutput.innerHTML = `<span style="color:#be123c;">Error: ${escapeHtml(err.message)}</span>`;
    }
  }

  async function handleUploadCSV(evt) {
    evt.preventDefault();
    const file = els.csvFileInput.files?.[0];
    if (!file) return;

    const formData = new FormData();
    formData.append('file', file);
    els.uploadStatus.textContent = 'Mengunggah dan memproses CSV...';

    try {
      const res = await fetch('/api/upload-csv', { method: 'POST', body: formData });
      const data = await res.json();
      if (!res.ok) throw new Error(data.error || 'Unggah CSV gagal');

      updateDatasetHeader(data.active_dataset);
      els.uploadStatus.textContent = data.message;
      els.scenarioSelect.value = 'dataset';
      updateScenarioDescription();
    } catch (err) {
      els.uploadStatus.textContent = `Gagal: ${err.message}`;
    }
  }

  async function handleResetCSV() {
    try {
      const res = await fetch('/api/reset-csv', { method: 'POST' });
      const data = await res.json();
      if (!res.ok) throw new Error(data.error || 'Reset gagal');
      updateDatasetHeader(data.active_dataset);
      els.uploadStatus.textContent = data.message;
    } catch (err) {
      els.uploadStatus.textContent = `Gagal: ${err.message}`;
    }
  }

  // Event bindings
  els.btnRunBenchmark.addEventListener('click', runBenchmark);
  els.benchmarkForm.addEventListener('submit', (e) => {
    e.preventDefault();
    runBenchmark();
  });
  els.scenarioSelect.addEventListener('change', updateScenarioDescription);
  els.btnExportCSV.addEventListener('click', exportCSV);
  els.btnExportPNG.addEventListener('click', exportPNG);

  [els.chartMetric, els.chartScale, els.chartUnit].forEach((sel) => {
    sel.addEventListener('change', () => drawChart());
  });

  els.canvas.addEventListener('mousemove', handleCanvasMove);
  els.canvas.addEventListener('mouseleave', () => {
    els.tooltip.hidden = true;
  });

  window.addEventListener('resize', () => {
    if (state.lastResult) drawChart();
  });

  document.querySelectorAll('[data-preset]').forEach((btn) => {
    btn.addEventListener('click', () => {
      els.inputSizesField.value = btn.dataset.preset;
    });
  });

  document.querySelectorAll('[data-pair]').forEach((btn) => {
    btn.addEventListener('click', () => {
      const [d, f] = btn.dataset.pair.split(',');
      els.calcDosage.value = d;
      els.calcFreq.value = f;
      els.simplifyForm.requestSubmit();
    });
  });

  els.simplifyForm.addEventListener('submit', handleSimplify);
  els.uploadForm.addEventListener('submit', handleUploadCSV);
  els.btnResetCSV.addEventListener('click', handleResetCSV);

  // Init: muat info lalu langsung jalankan benchmark awal agar pengguna segera melihat hasil
  loadInitialInfo().then(() => runBenchmark());
})();
