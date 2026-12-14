import { showView } from './navigation';
import { showHtmxModal } from './lib/dom';
import { expose } from './lib/expose';

export function showTimeline(): void {
  showView('timeline');
  const el = document.getElementById('timelineContent')!;
  el.setAttribute('hx-get', '/htmx/timeline');
  el.setAttribute('hx-trigger', 'load');
  el.setAttribute('hx-swap', 'innerHTML');
  el.innerHTML = '<div class="ornament">✧ Loading timeline... ✧</div>';
  window.htmx.process(el);
}

export function showNewTimelineEvent(): void {
  showTimeline();
  showHtmxModal('New Event', '/htmx/timeline/new');
}

expose('showTimeline', showTimeline);
expose('showNewTimelineEvent', showNewTimelineEvent);
