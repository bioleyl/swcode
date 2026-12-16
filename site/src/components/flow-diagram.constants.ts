/** The three parts of swcode as the diagram draws them, from the person to the model. */
export const FLOW_PARTS = [
  {
    icon: 'smartphone',
    name: 'Web app',
    text: 'On your computer or your phone: follow the agent, answer it, approve what it asks.',
  },
  {
    icon: 'cpu',
    name: 'swcode daemon',
    text: 'Runs the agent loop and its tools on your machine: sessions, files, commands, permissions.',
  },
  {
    icon: 'server',
    name: 'Your LLM server',
    text: 'llama.cpp, vLLM or any OpenAI-compatible API, with the model you chose.',
  },
] as const;

/** What travels between two parts, in order: between the app and the daemon, then the daemon and the model. */
export const FLOW_LINKS = ['WebSocket', 'HTTP'] as const;
