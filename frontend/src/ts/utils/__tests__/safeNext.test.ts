import { expect, test, describe } from 'bun:test';
import { safeNext } from '../safeNext';

// safeNext resolves against window.location.origin.
(globalThis as unknown as { window: { location: { origin: string } } }).window =
  {
    location: { origin: 'https://spyal.example' },
  };

describe('safeNext', () => {
  test('keeps in-app paths', () => {
    expect(safeNext('/room/abc123')).toBe('/room/abc123');
    expect(safeNext('/games?q=spy')).toBe('/games?q=spy');
    expect(safeNext('/')).toBe('/');
  });

  test('rejects scheme-relative targets that pass a leading-slash check', () => {
    expect(safeNext('//evil.com')).toBe('/');
    expect(safeNext('//evil.com/room/x')).toBe('/');
    expect(safeNext('///evil.com')).toBe('/');
    expect(safeNext('/\\evil.com')).toBe('/');
  });

  test('rejects absolute and non-http targets', () => {
    expect(safeNext('https://evil.com')).toBe('/');
    expect(safeNext('http://evil.com/x')).toBe('/');
    expect(safeNext('javascript:alert(1)')).toBe('/');
    expect(safeNext('data:text/html,<script>alert(1)</script>')).toBe('/');
  });

  test('falls back for empty input', () => {
    expect(safeNext('')).toBe('/');
    expect(safeNext(null)).toBe('/');
    expect(safeNext(undefined)).toBe('/');
  });
});
