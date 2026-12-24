import { expose } from '../lib/expose';
import { currentCampaign } from '../lib/state';

function sortList(key: string, order: 'asc' | 'desc' = 'asc') {
  const container = document.getElementById(key + 'List');
  if (!container) return;
  const items = Array.from(container.querySelectorAll('.inv-item'));
  const sorted = items.sort((a, b) => {
    const va = a.getAttribute('data-sort') || a.textContent?.trim() || '';
    const vb = b.getAttribute('data-sort') || b.textContent?.trim() || '';
    const na = parseFloat(va), nb = parseFloat(vb);
    if (!isNaN(na) && !isNaN(nb)) return order === 'asc' ? na - nb : nb - na;
    return order === 'asc' ? va.localeCompare(vb) : vb.localeCompare(va);
  });
  sorted.forEach(item => container.appendChild(item));
}
expose('sortList', sortList);

expose('switchCampaign', function () {
  (window as any).loadCampaignPicker();
});

expose('switchCharacter', function () {
  if (!currentCampaign) {
    (window as any).loadCampaignPicker();
    return;
  }
  (window as any).loadCharacterPicker(currentCampaign.id);
});

expose('getCurrentCampaign', () => currentCampaign);

export { sortList };
