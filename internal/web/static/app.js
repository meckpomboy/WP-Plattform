// Live log of a job. Output is untrusted, so it is only ever set as text.
const log = document.getElementById('joblog');
if (log && log.dataset.live) {
  const problem = document.getElementById('joberror');
  const poll = async () => {
    try {
      const res = await fetch(log.dataset.url, { redirect: 'error', cache: 'no-store' });
      if (!res.ok) throw new Error(res.status);
      log.textContent = await res.text();
      problem.hidden = true;
      // Reload once the state changes, so the page shows the new state.
      if (res.headers.get('X-Job-Status') !== log.dataset.live) return location.reload();
    } catch {
      problem.hidden = false;
    }
    setTimeout(poll, 1500);
  };
  setTimeout(poll, 1500);
}

// Collapsible navigation on small screens. Without JavaScript the menu stays visible.
const button = document.getElementById('menubtn');
if (button) {
  document.documentElement.classList.add('js');
  button.addEventListener('click', () => {
    const open = document.getElementById('menu').classList.toggle('open');
    button.setAttribute('aria-expanded', open);
  });
}
