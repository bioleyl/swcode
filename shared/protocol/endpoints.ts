/** The daemon's addresses, shared by the server that answers them and the app that calls them. */
export const API_PREFIX = '/api/';

export const ENDPOINTS = {
  // GET ?project=<id>: what the project keeps of its structure; POST reads the code again and keeps it.
  architecture: '/api/architecture',
  // POST ?project=<id>: one analysis the project reads, or the order of the layers it declares.
  architectureChoice: '/api/architecture/choice',
  // POST ?project=<id>: what the person made of one problem the report found.
  architectureDecision: '/api/architecture/decision',
  // GET: what closing the desktop app would stop, and the warning its window shows first.
  closing: '/api/closing',
  // GET: the paired phones; DELETE /api/devices/<id> forgets one, its token with it.
  devices: '/api/devices',
  health: '/api/health',
  // GET /api/images/<session>/<file>: a picture the agent made, as the daemon keeps it to show.
  images: '/api/images',
  // GET ?project=<id>: the project's MCP servers and where each stands, started if they were not; POST reaches
  // them all again.
  mcp: '/api/mcp',
  // GET /api/mockups/<session>: the UI proposals the agent drew, newest first; GET /api/mockups/<session>/<name>
  // shows one, its scripts held back; DELETE removes one from the workspace.
  mockups: '/api/mockups',
  // GET the llm-servers and the presets, with their keys; PUT them all, in use at once.
  models: '/api/models',
  // POST a pairing number, without a token: the app that shows it gets a token of its own. Open to anyone, the number
  // being the secret, which `swcode pair` makes wait here first.
  pairing: '/api/pairing',
  // POST a pairing number to wait for, behind the token: what `swcode pair <number>` does.
  pairingPending: '/api/pairing/pending',
  // GET the daemon's push key; POST a browser's push subscription, DELETE it by its address.
  push: '/api/push',
  // GET the settings in use, PUT new ones (the daemon restarts).
  // GET ?project=<id>: whether the project's host can run its sessions' commands in a sandbox.
  sandbox: '/api/sandbox',
  settings: '/api/settings',
  // POST an llm-server's address: the models it serves.
  settingsModels: '/api/settings/models',
  // POST a setup link: what it sets up, without using it.
  setupLink: '/api/setup-link',
  // POST a setup link and a folder: the project it sets up there, cloned, with its token and MCP server.
  setupLinkUse: '/api/setup-link/use',
  // GET ?project=<id>: the skills the project's sessions find, read on its host.
  skills: '/api/skills',
  socket: '/api/socket',
  // GET whether this daemon starts with its computer, and how; PUT how it should (the Windows app only).
  startup: '/api/startup',
  status: '/api/status',
  // POST: the daemon shuts down, as on Ctrl+C.
  stop: '/api/stop',
  // GET where the swcode-base skill is, with ?project=<id>; POST has npx skills put it in the project, DELETE take
  // it out of it. All on the project's host.
  swcodeBase: '/api/swcode-base',
  // PUT has npx skills install swcode-base in the home, DELETE take it out of it: the home on the host of the
  // ?project=<id>, this computer's without one.
  swcodeBaseHome: '/api/swcode-base/home',
  // GET whether this computer's tailnet can give swcode an HTTPS address, and the address; POST has Tailscale serve
  // swcode there.
  tailnet: '/api/tailnet',
  // GET the version that runs and what is known of a newer one; PUT whether to look every 10 minutes.
  update: '/api/update',
  // POST: look for a newer version now.
  updateCheck: '/api/update/check',
  // POST: install the newer version found, in place of the program that runs, which then restarts.
  updateInstall: '/api/update/install',
} as const;

/** The access token travels in this query parameter: a browser cannot set headers on a WebSocket. */
export const TOKEN_PARAM = 'token';

/** The project whose skills `GET /api/skills` lists travels in this query parameter. */
export const PROJECT_PARAM = 'project';

export const BEARER_PREFIX = 'Bearer ';
