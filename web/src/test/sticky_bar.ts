export function showStickyBar<T extends HTMLElement>(element: T): T {
  element.style.display = 'flex';
  return element;
}
