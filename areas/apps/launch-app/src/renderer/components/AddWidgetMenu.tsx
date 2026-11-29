import { useState } from 'react';
import type { SignalDefinition } from '../../shared/data-source';
import type { ComponentType } from './BaseComponent';

/** Widget types the menu offers. Add an entry when a new widget is registered. */
const WIDGET_TYPES: { type: ComponentType; label: string }[] = [
  { type: 'numeric', label: 'Numeric' },
  { type: 'progress-bar', label: 'Progress bar' },
  { type: 'gauge', label: 'Gauge' },
];

interface AddWidgetMenuProps {
  /** Channels the user can pick from. */
  signals: readonly SignalDefinition[];
  /** Called when the user clicks Add, with the chosen type and channels. */
  onAdd: (componentType: ComponentType, channels: string[]) => void;
}

/** Lets the user pick a widget type and channels, then add the widget. */
export function AddWidgetMenu({ signals, onAdd }: AddWidgetMenuProps) {
  const [type, setType] = useState<ComponentType>(WIDGET_TYPES[0].type);
  const [selected, setSelected] = useState<string[]>([]);

  const toggle = (id: string) =>
    setSelected(
      selected.includes(id)
        ? selected.filter((s) => s !== id)
        : [...selected, id],
    );

  return (
    <div className="add-widget-menu">
      <select
        aria-label="Widget type"
        value={type}
        onChange={(e) => setType(e.target.value as ComponentType)}
      >
        {WIDGET_TYPES.map((option) => (
          <option key={option.type} value={option.type}>
            {option.label}
          </option>
        ))}
      </select>
      <fieldset>
        <legend>Channels</legend>
        {signals.map((signal) => (
          <label key={signal.id}>
            <input
              type="checkbox"
              checked={selected.includes(signal.id)}
              onChange={() => toggle(signal.id)}
            />
            {signal.label}
          </label>
        ))}
      </fieldset>
      <button
        disabled={selected.length === 0}
        onClick={() => onAdd(type, selected)}
      >
        Add widget
      </button>
    </div>
  );
}
