import { GlobalRegistrator } from '@happy-dom/global-registrator';

const SERVER_URL = 'http://localhost/';

/**
 * Installs happy-dom as Node's globals. It must come before the site's bundle loads: a component's class extends
 * HTMLElement as its module is evaluated.
 */
export function installServerDom(): void {
  GlobalRegistrator.register({
    settings: {
      disableCSSFileLoading: true,
      disableJavaScriptEvaluation: true,
      disableJavaScriptFileLoading: true,
    },
    url: SERVER_URL,
  });
}

/** happy-dom remembers every query made in the document until the document's own children change. */
export function releaseDocumentCaches(): void {
  document.appendChild(document.createComment('')).remove();
}

export async function uninstallServerDom(): Promise<void> {
  await GlobalRegistrator.unregister();
}
