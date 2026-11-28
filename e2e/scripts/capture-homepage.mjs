#!/usr/bin/env node
import { chromium } from '@playwright/test';
import { mkdir, writeFile } from 'node:fs/promises';
import path from 'node:path';
import { execSync } from 'node:child_process';

const baseURL = (process.argv[2] ?? 'http://localhost:2626').replace(/\/$/, '');
const outDir = process.argv[3] ?? '/opt/cursor/artifacts';
const prefix = process.argv[4] ?? 'after';

const homePath = `${baseURL}/cchoice/`;

await mkdir(outDir, { recursive: true });

let html = '';
try {
  html = execSync(`curl -sS "${homePath}"`, {
    encoding: 'utf8',
    maxBuffer: 50 * 1024 * 1024,
  });
} catch (err) {
  console.error('curl failed', err);
  process.exit(1);
}

const imgCount = (html.match(/<img/gi) ?? []).length;
const lazyCount = (html.match(/loading="lazy"/gi) ?? []).length;
const metrics = {
  baseURL,
  homePath,
  htmlBytes: Buffer.byteLength(html, 'utf8'),
  imgTags: imgCount,
  lazyLoadedImgs: lazyCount,
  capturedAt: new Date().toISOString(),
};
await writeFile(
  path.join(outDir, `${prefix}-homepage-metrics.json`),
  JSON.stringify(metrics, null, 2),
);

const viewports = [
  { name: 'desktop-1440w', width: 1440, height: 900 },
  { name: 'mobile-390w', width: 390, height: 844 },
];

const browser = await chromium.launch();
for (const vp of viewports) {
  const page = await browser.newPage({
    viewport: { width: vp.width, height: vp.height },
  });
  await page.goto(homePath, { waitUntil: 'networkidle' });
  await page.screenshot({
    path: path.join(outDir, `${prefix}-homepage-${vp.name}.png`),
    fullPage: true,
  });
  await page.close();
}
await browser.close();

console.log(JSON.stringify(metrics));