import { Jadis } from '@jadis/core';
import { JlIcon } from '@syware/jlib';

import '../icons';
import { FLOW_LINKS, FLOW_PARTS } from './flow-diagram.constants';
import styles from './flow-diagram.css?inline';

const PART_ICON_SIZE = 22;

/** How swcode is made: the app talks to the daemon, the daemon to the model, each part a box and each link an arrow. */
export default class FlowDiagram extends Jadis {
  static readonly selector = 'flow-diagram';

  templateHtml(): Node {
    return (
      <ol aria-label="How swcode is made">
        {FLOW_PARTS.map((part, index) => (
          <>
            <li class="part">
              <span class="icon">
                <JlIcon name={part.icon} size={PART_ICON_SIZE} />
              </span>
              <strong>{part.name}</strong>
              <span class="text">{part.text}</span>
            </li>
            {index < FLOW_LINKS.length ? (
              <li class="link" aria-hidden="true">
                <span>{FLOW_LINKS[index]}</span>
              </li>
            ) : null}
          </>
        ))}
      </ol>
    );
  }

  templateCss(): string {
    return styles;
  }
}

FlowDiagram.register();
