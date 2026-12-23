import { showView } from './navigation';
import { showHtmxModal } from './lib/dom';
import { expose } from './lib/expose';
import { currentCampaign } from './lib/state';

export function showTimeline(): void {
  showView('timeline');
  const el = document.getElementById('timelineContent')!;
  const campaignId = currentCampaign?.id;
  el.setAttribute('hx-get', campaignId ? `/htmx/timeline?campaign_id=${campaignId}` : '/htmx/timeline');
  el.setAttribute('hx-trigger', 'load');
  el.setAttribute('hx-swap', 'innerHTML');
  el.innerHTML = '<div class="ornament">✧ Loading timeline... ✧</div>';
  window.htmx.process(el);
}

export function showNewTimelineEvent(): void {
  showTimeline();
  const campaignId = currentCampaign?.id;
  showHtmxModal('New Event', campaignId ? `/htmx/timeline/new?campaign_id=${campaignId}` : '/htmx/timeline/new');
}

expose('showTimeline', showTimeline);
expose('showNewTimelineEvent', showNewTimelineEvent);
