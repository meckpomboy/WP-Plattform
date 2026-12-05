// Collapsible navigation on small screens. Without JavaScript the menu stays visible.
const button = document.getElementById('menubtn');
if (button) {
  document.documentElement.classList.add('js');
  button.addEventListener('click', () => {
    const open = document.getElementById('menu').classList.toggle('open');
    button.setAttribute('aria-expanded', open);
  });
}
