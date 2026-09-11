import { fetchPage } from './fetchPage';
import { loadPage } from './loadPage';

export const navigateToPage = async (href: string) => {
  const location = await fetchPage(href);
  await loadPage(location);
};
