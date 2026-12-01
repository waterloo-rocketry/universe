import ProgressBar from './../components/ProgressBar';
import { Gauge } from './../components/Gauge';
import NumericWidget from './../components/NumericWidget';
import { SignalDefinition } from '../../shared/data-source';
import type { ComponentType as ReactComponentType } from 'react';
import { WidgetProps } from '../components/BaseComponent';
import { ComponentType } from '../components/BaseComponent';

/**
 * The registry widgets must provide when registering themselves.
 */
export interface WidgetRegistry {
  /**
   * The rendering function of the widget
   * @param props the property as described
   * @returns the rendered widget
   */
  renderingFunction: ReactComponentType<WidgetProps>;
  /**
   * The available actions (configs) the widget can perform.
   * When the user chose an action, the corresponding function is called.
   *
   * A function to update the config is also supplied.
   *
   * There is also an additional function to set an overlay to display the widget's settings screen.
   */
  availableActions: Record<
    string,
    (
      config: object,
      updateConfig: (config: object) => void,
      requestOverlay: (callback?: () => void) => void,
    ) => void
  >;
  /** The widget can chose an override message when chanenl errors */
  overrideErrorMessage?: string;
  /** Whether this widget can handle the channel. Used for type switching */
  canHandleChannel: (channels: (SignalDefinition | undefined)[]) => boolean;
  /**
   * When switch component type, the old compoent's config shall be preserved by best effort.
   * This function is responsible for preserving the config as much as possible
   */
  transformConfig: (config?: object) => object;
  /**
   * The display name shown to the operator
   */
  displayName: string;
}

const singleNumeric = (channels: (SignalDefinition | undefined)[]) =>
  channels.length == 1 && channels[0]?.kind == 'number';

const parseMinMaxConfig = (config?: object): object => {
  if (!config) return { min: 0, max: 100 };
  const min = 'min' in config ? (config['min'] as number) : 0;
  const max = 'max' in config ? (config['max'] as number) : 100;
  return min < max ? { min, max } : { min: 0, max: 100 };
};

/**
 * Register all widgets
 */
export const registeredWidgets: Record<
  ComponentType,
  WidgetRegistry | undefined
> = {
  'progress-bar': {
    renderingFunction: ProgressBar,
    availableActions: {},
    canHandleChannel: singleNumeric,
    transformConfig: parseMinMaxConfig,
    displayName: 'Progress Bar',
  },
  gauge: {
    renderingFunction: Gauge,
    availableActions: {},
    canHandleChannel: singleNumeric,
    transformConfig: parseMinMaxConfig,
    displayName: 'Gauge',
  },
  numeric: {
    renderingFunction: NumericWidget,
    availableActions: {},
    canHandleChannel: singleNumeric,
    transformConfig: () => {
      return {};
    },
    displayName: 'Numeric',
  },
  plot: undefined,
  undefined: undefined,
};
