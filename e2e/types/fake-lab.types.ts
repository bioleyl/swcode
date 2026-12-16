/** A server that gives setup links to a project, with its repository and its MCP server behind a token. */
export interface FakeLab {
  /** A link to its project, as the person pastes it. */
  link: string;
  /** Its address, as git keeps the login for it. */
  url: string;
  /** The machines it was told its project is set up on. */
  machines: string[];
  stop(): Promise<void>;
}
