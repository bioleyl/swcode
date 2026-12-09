import { Jadis } from '@jadis/core';
import { JlIcon } from '@syware/jlib';

import '../icons';
import { COMPUTERS_DIAGRAM_COMPUTERS, COMPUTERS_DIAGRAM_DEVICES } from './computers-diagram.constants';
import styles from './computers-diagram.css?inline';

const DEVICE_ICON_SIZE = 18;
const COMPUTER_ICON_SIZE = 20;

/** One app holding several computers: each its own swcode, model and sessions, the app switching between them. */
export default class ComputersDiagram extends Jadis {
  static readonly selector = 'computers-diagram';

  templateHtml(): Node {
    return (
      <figure aria-label="One app, several computers">
        <div class="app">
          <strong>One app</strong>
          <ul class="devices">
            {COMPUTERS_DIAGRAM_DEVICES.map((device) => (
              <li>
                <JlIcon name={device.icon} size={DEVICE_ICON_SIZE} />
                {device.name}
              </li>
            ))}
          </ul>
        </div>
        <div class="links" aria-hidden="true">
          {COMPUTERS_DIAGRAM_COMPUTERS.map(() => (
            <span />
          ))}
        </div>
        <ul class="computers">
          {COMPUTERS_DIAGRAM_COMPUTERS.map((computer) => (
            <li class="computer" data-tone={computer.tone}>
              <span class="icon">
                <JlIcon name="cpu" size={COMPUTER_ICON_SIZE} />
              </span>
              <span class="name">{computer.name}</span>
              <span class="model">{computer.model}</span>
              <span class="state">{computer.state}</span>
            </li>
          ))}
        </ul>
      </figure>
    );
  }

  templateCss(): string {
    return styles;
  }
}

ComputersDiagram.register();
