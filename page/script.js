'use strict';
const count = document.getElementById('count');
const show = (n) => { count.textContent = n.toLocaleString('en-US'); };

async function about() {
  const answer = await fetch('api/about');
  if (!answer.ok) throw new Error(answer.status);
  const { count: n, version, started } = await answer.json();
  show(n);
  document.getElementById('about').textContent = `${version}, running since ${new Date(started).toLocaleString('en-US', { dateStyle: 'medium', timeStyle: 'short' })},`;
}

document.getElementById('press').addEventListener('click', async () => {
  try {
    const answer = await fetch('api/press', { method: 'POST' });
    if (answer.ok) show((await answer.json()).count);
  } catch { /* The phone is away for a moment. */ }
});

// The browser connects again by itself, for example after an update of the web app.
const live = new EventSource('api/live');
live.onmessage = (event) => show(Number(event.data));
live.onopen = () => about().catch(() => {});
about().catch(() => {});
