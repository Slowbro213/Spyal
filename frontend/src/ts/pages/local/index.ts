import { pageLocalCache, pageLocalDestroy, pageLocalInit } from './local';
import type { Page } from '@alspy/pages/types';

export const localPage: Page = {
  pageInit: pageLocalInit,
  pageDestroy: pageLocalDestroy,
  pageCache: pageLocalCache,
};
