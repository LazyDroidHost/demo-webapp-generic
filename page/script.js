'use strict';
const count = document.getElementById('count');
const show = (n) => { count.textContent = n.toLocaleString('en-US'); };

async function about() {
  const answer = await fetch('api/about');
  if (!answer.ok) throw new Error(answer.status);
  const { count: n, version, started, headline, color, canReset } = await answer.json();
  show(n);
  document.getElementById('headline').textContent = document.title = headline;
  document.documentElement.dataset.color = color;
  document.getElementById('reset').hidden = !canReset;
  document.getElementById('about').textContent = `${version}, running since ${new Date(started).toLocaleString('en-US', { dateStyle: 'medium', timeStyle: 'short' })},`;
}

document.getElementById('press').addEventListener('click', async () => {
  try {
    const answer = await fetch('api/press', { method: 'POST' });
    if (answer.ok) show((await answer.json()).count);
  } catch { /* The phone is away for a moment. */ }
});

document.getElementById('reset').addEventListener('submit', async (event) => {
  event.preventDefault();
  const form = event.target;
  const wrong = document.getElementById('wrong');
  try {
    const answer = await fetch('api/reset', { method: 'POST', body: new URLSearchParams(new FormData(form)) });
    wrong.textContent = answer.ok ? '' : await answer.text();
    if (answer.ok) { show(0); form.reset(); }
  } catch { wrong.textContent = "The phone doesn't answer."; }
});

// The browser connects again by itself, for example after an update of the web app.
const live = new EventSource('api/live');
live.onmessage = (event) => show(Number(event.data));
live.onopen = () => about().catch(() => {});
about().catch(() => {});
