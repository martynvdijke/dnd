import { expose } from '../lib/expose';
import { esc, attrEscape, toast } from '../lib/dom';
import { api } from './state';

function auditFilterValue(id: string): string {
  const el = document.getElementById(id) as HTMLInputElement | HTMLSelectElement | null;
  return el ? String(el.value || '').trim() : '';
}

async function loadAuditLog() {
  const tbody = document.getElementById('auditBody');
  if (!tbody) return;
  const params = new URLSearchParams();
  const map: Array<[string, string]> = [
    ['actor', 'auditActorFilter'],
    ['action', 'auditActionFilter'],
    ['entity_type', 'auditEntityTypeFilter'],
    ['entity_id', 'auditEntityIdFilter'],
    ['ip', 'auditIpFilter'],
    ['status', 'auditStatusFilter'],
    ['from', 'auditFromFilter'],
    ['to', 'auditToFilter'],
  ];
  for (const [param, id] of map) {
    const v = auditFilterValue(id);
    if (v) params.set(param, v);
  }
  params.set('limit', '200');
  try {
    const res = await api('GET', '/api/admin/audit-log?' + params.toString());
    const entries = res?.entries || [];
    const count = document.getElementById('auditCount');
    const pageInfo = document.getElementById('auditPageInfo');
    if (count) count.textContent = `${entries.length} of ${res?.total ?? entries.length} entries`;
    if (pageInfo) pageInfo.textContent = entries.length ? 'Newest first' : '';
    (window as any).__lastAuditEntries = entries;
    if (!entries.length) {
      tbody.innerHTML = '<tr><td colspan="8" class="text-muted text-center">No audit entries match these filters</td></tr>';
      return;
    }
    const badge: Record<string, string> = {
      success: 'bg-success',
      failure: 'bg-danger',
      denied: 'bg-warning text-dark',
    };
    tbody.innerHTML = entries.map((e: any, idx: number) => {
      const ts = e.created_at ? new Date(e.created_at).toLocaleString() : '-';
      const actor = e.actor_username || e.actor_id || e.actor_type || '-';
      const actorMeta = [e.actor_role, e.auth_method].filter(Boolean).join(' · ');
      const entity = e.entity_type ? `${e.entity_type}${e.entity_id ? ' #' + e.entity_id : ''}` : '-';
      const cls = badge[e.outcome] || 'bg-secondary';
      const detailId = `auditDetail_${idx}`;
      const hasMeta = e.metadata && Object.keys(e.metadata).length > 0;
      const metaHtml = hasMeta
        ? '<dl class="mb-0">' + Object.entries(e.metadata).map(([k, v]) =>
            `<dt class="small text-muted">${esc(k)}</dt><dd class="small mb-1"><code>${esc(JSON.stringify(v))}</code></dd>`).join('') + '</dl>'
        : '<span class="text-muted small">No details</span>';
      const detailParts = [
        `<div class="small"><strong>User-Agent:</strong> ${esc(e.user_agent || '-')}</div>`,
        e.http_status ? `<div class="small"><strong>HTTP:</strong> ${esc(String(e.http_status))}</div>` : '',
        metaHtml,
      ].filter(Boolean).join('');
      return `<tr class="js-toggle-audit-detail" style="cursor:pointer" data-detail-id="${attrEscape(detailId)}">
        <td class="small">${esc(ts)}</td>
        <td>${esc(actor)}${actorMeta ? `<div class="small text-muted">${esc(actorMeta)}</div>` : ''}</td>
        <td class="small"><code>${esc(e.ip || '-')}</code></td>
        <td><code class="small">${esc(e.action || '-')}</code></td>
        <td class="small">${esc(entity)}</td>
        <td class="small">${esc(e.summary || '-')}</td>
        <td><span class="badge ${cls}">${esc(e.outcome || '-')}</span></td>
        <td class="small text-muted">${e.http_status ? `HTTP ${esc(String(e.http_status))}` : ''}</td>
      </tr>
      <tr id="${detailId}" style="display:none">
        <td colspan="8">${detailParts}</td>
      </tr>`;
    }).join('');
    tbody.querySelectorAll<HTMLTableRowElement>('.js-toggle-audit-detail').forEach(row => {
      row.addEventListener('click', () => {
        const detail = document.getElementById(row.dataset.detailId || '');
        if (!detail) return;
        detail.style.display = detail.style.display === 'none' ? 'table-row' : 'none';
      });
    });
  } catch (e: any) {
    tbody.innerHTML = '<tr><td colspan="8" class="text-danger text-center">Failed to load audit trail</td></tr>';
  }
}

function clearAuditFilters() {
  for (const id of ['auditActorFilter', 'auditActionFilter', 'auditEntityTypeFilter', 'auditEntityIdFilter', 'auditIpFilter', 'auditStatusFilter', 'auditFromFilter', 'auditToFilter']) {
    const el = document.getElementById(id) as HTMLInputElement | HTMLSelectElement | null;
    if (el) el.value = '';
  }
  loadAuditLog();
}

async function exportAuditLog() {
  const entries: any[] = (window as any).__lastAuditEntries || [];
  if (!entries.length) { toast('No audit entries to export', true); return; }
  const cols = ['created_at', 'actor_type', 'actor_id', 'actor_username', 'actor_role', 'auth_method', 'ip', 'user_agent', 'action', 'entity_type', 'entity_id', 'summary', 'metadata', 'outcome', 'http_status'];
  const rows = entries.map((e) => cols.map((c) => {
    const v = c === 'metadata' ? JSON.stringify(e.metadata || {}) : (e[c] ?? '');
    return '"' + String(v).replace(/"/g, '""') + '"';
  }).join(','));
  const blob = new Blob([cols.join(',') + '\n' + rows.join('\n')], { type: 'text/csv' });
  const a = document.createElement('a');
  a.href = URL.createObjectURL(blob);
  a.download = 'audit-log.csv';
  a.click();
  URL.revokeObjectURL(a.href);
  toast('Audit trail exported (' + entries.length + ' entries)');
}

expose('loadAuditLog', loadAuditLog);
expose('clearAuditFilters', clearAuditFilters);
expose('exportAuditLog', exportAuditLog);
