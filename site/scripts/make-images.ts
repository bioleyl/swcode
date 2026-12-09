// Makes the site's pictures from the screenshots `npm run screenshots` takes at the root (docs/*.png): WebP at the widths the pages show them, and
// the picture a link shows when it is shared. Run it again when a screenshot changes (npm run images); the WebP files
// are committed, so the build needs no browser.
//
// There is no image tool on every machine, so the browser that the e2e tests install draws and encodes them.
import { readFile, writeFile } from 'node:fs/promises';
import { join } from 'node:path';

import { chromium } from 'playwright-core';

const SCREENSHOTS = '../docs';
const OUT = 'public/images';
const WEBP_QUALITY = 0.82;

/** Each screenshot, light and dark, at the widths `srcset` offers; the last is the full size it opens at. */
const SHOTS = [
  { name: 'screenshot-code', widths: [960, 1440, 2160, 2880] },
  { name: 'screenshot-chat', widths: [960, 1440, 2880] },
  { name: 'screenshot-phone', widths: [390, 780, 1170] },
  { name: 'screenshot-question', widths: [960, 1440, 2560] },
  { name: 'screenshot-permission', widths: [960, 1440, 2560] },
  { name: 'screenshot-subagents', widths: [960, 1440, 2560] },
  { name: 'screenshot-changes', widths: [960, 1440, 2560] },
  { name: 'screenshot-review', widths: [960, 1440, 2560] },
  { name: 'screenshot-workflow', widths: [960, 1440, 2560] },
] as const;
const THEMES = ['light', 'dark'] as const;

/** The picture a shared link shows: the top of the light screenshot. */
const SOCIAL = { file: 'social.png', from: 'screenshot-code-light', height: 630, width: 1200 } as const;

/** Runs in the page: draws a PNG at a width (and, for the social picture, crops its top) and encodes it. */
const ENCODE = `async ({ png, width, height, type, quality }) => {
  const image = new Image();
  image.src = 'data:image/png;base64,' + png;
  await image.decode();
  const scaledHeight = Math.round((image.naturalHeight * width) / image.naturalWidth);
  const canvas = document.createElement('canvas');
  canvas.width = width;
  canvas.height = height ?? scaledHeight;
  const context = canvas.getContext('2d');
  context.imageSmoothingQuality = 'high';
  context.drawImage(image, 0, 0, width, scaledHeight);
  const blob = await new Promise((done) => canvas.toBlob(done, type, quality));
  const bytes = new Uint8Array(await blob.arrayBuffer());
  let text = '';
  for (const byte of bytes) text += String.fromCharCode(byte);
  return btoa(text);
}`;

interface Encoding {
  png: string;
  width: number;
  height?: number;
  type: string;
  quality?: number;
}

async function makeImages(): Promise<void> {
  const browser = await chromium.launch();
  const page = await browser.newPage();
  const encode = async (encoding: Encoding): Promise<Buffer> => {
    const encoded: unknown = await page.evaluate(`(${ENCODE})(${JSON.stringify(encoding)})`);
    if (typeof encoded !== 'string') {
      throw new Error('The browser gave back no picture');
    }
    return Buffer.from(encoded, 'base64');
  };
  const pngOf = async (name: string): Promise<string> =>
    (await readFile(join(SCREENSHOTS, `${name}.png`))).toString('base64');

  for (const shot of SHOTS) {
    for (const theme of THEMES) {
      const png = await pngOf(`${shot.name}-${theme}`);
      for (const width of shot.widths) {
        const file = `${shot.name}-${theme}-${width}.webp`;
        await writeFile(join(OUT, file), await encode({ png, quality: WEBP_QUALITY, type: 'image/webp', width }));
        console.log(`  ${file}`);
      }
    }
  }
  const social = await encode({
    height: SOCIAL.height,
    png: await pngOf(SOCIAL.from),
    type: 'image/png',
    width: SOCIAL.width,
  });
  await writeFile(join(OUT, SOCIAL.file), social);
  console.log(`  ${SOCIAL.file}`);
  await browser.close();
}

await makeImages();
