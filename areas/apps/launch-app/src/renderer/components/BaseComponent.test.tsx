import { fireEvent, render, screen, within } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import BaseComponent, { type BaseComponentProp } from './BaseComponent';
import { applyFrame, createTelemetryState } from '../data/channel-store';
import { TelemetryContext } from '../data/telemetry-context';
import type { Telemetry } from '../data/useTelemetry';
import {
  getMockFixture,
  MOCK_SIGNALS,
  type MockScenario,
} from '../data/mock/fixtures';

const NOW = getMockFixture().timestampMs;
const updateConfig = vi.fn();
const requestOverlay = vi.fn();
const hide = vi.fn();

function telemetry(scenarios: MockScenario[] = [], nowMs = NOW): Telemetry {
  let state = createTelemetryState(MOCK_SIGNALS);
  for (const scenario of scenarios)
    state = applyFrame(state, getMockFixture(scenario));
  return { state, nowMs, stream: 'connected' };
}

function renderBase(value: Telemetry, props: Partial<BaseComponentProp> = {}) {
  const config: BaseComponentProp = {
    id: 'w1',
    componentType: 'progress-bar',
    channels: ['test.pressure'],
    updateConfig,
    requestOverlay,
    hide,
    ...props,
  };
  return render(
    <TelemetryContext.Provider value={value}>
      <BaseComponent {...config} />
    </TelemetryContext.Provider>,
  );
}

describe('BaseComponent', () => {
  beforeEach(() => vi.clearAllMocks());
  afterEach(() => vi.restoreAllMocks());

  it('renders the registered widget from its channels and config', () => {
    const { container } = renderBase(telemetry(['nominal']), {
      config: { min: 30, max: 50 },
      width: 200,
      height: 80,
    });
    expect(screen.getByText('42 kPa')).toBeInTheDocument();
    expect(container.querySelector('.progress-bar__fill')).toHaveStyle({
      width: '60%',
    });
    expect(screen.getByRole('heading')).toHaveTextContent('Test pressure');
    expect(container.querySelector('section')).toHaveClass(
      'widget--progress-bar',
      'widget--active',
    );
    expect(container.querySelector('section')).toHaveAttribute(
      'data-widget-id',
      'w1',
    );
  });

  it('uses an explicit title and keeps the widget mounted through status changes', () => {
    const config: BaseComponentProp = {
      id: 'w1',
      componentType: 'progress-bar',
      channels: ['test.pressure'],
      title: 'Pressure',
      updateConfig,
      requestOverlay,
      hide,
    };
    const { rerender } = render(
      <TelemetryContext.Provider value={telemetry(['nominal'])}>
        <BaseComponent {...config} />
      </TelemetryContext.Provider>,
    );
    const bar = screen.getByText('42 kPa').closest('.progress-bar');
    rerender(
      <TelemetryContext.Provider value={telemetry(['stale'])}>
        <BaseComponent {...config} />
      </TelemetryContext.Provider>,
    );
    expect(screen.getByRole('heading')).toHaveTextContent('Pressure (stale)');
    expect(screen.getByText('42 kPa · stale').closest('.progress-bar')).toBe(
      bar,
    );
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('shows disconnected status without covering the widget', () => {
    const { container } = renderBase(telemetry(['nominal', 'disconnected']));
    expect(screen.getByRole('heading')).toHaveTextContent('(disconnected)');
    expect(container.querySelector('section')).toHaveClass(
      'widget--disconnected',
    );
    expect(container.querySelector('.widget__content')).toHaveAttribute(
      'aria-hidden',
      'false',
    );
  });

  it.each([
    [[], 'no-data', 'No data!'],
    [['missing'], 'missing', 'Missing data!'],
    [['invalid'], 'invalid', 'Invalid channel data!'],
  ] as [MockScenario[], string, string][])(
    'covers the widget for %s with %s status',
    (scenarios, status, message) => {
      const { container } = renderBase(telemetry(scenarios));
      expect(container.querySelector('section')).toHaveClass(
        `widget--${status}`,
      );
      expect(screen.getByRole('alert')).toHaveTextContent(
        `Test pressure - ${message}`,
      );
      expect(container.querySelector('.progress-bar')).toBeInTheDocument();
      expect(container.querySelector('.widget__content')).toHaveAttribute(
        'aria-hidden',
        'true',
      );
    },
  );

  it('preserves channel order and reports a missing channel by ID', () => {
    const { container } = renderBase(telemetry(['nominal']), {
      channels: ['test.pressure', 'unknown', 'test.temperature'],
    });
    expect(screen.getByRole('heading')).toHaveTextContent(
      'Test pressure | unknown | Test temperature',
    );
    expect(container.querySelector('section')).toHaveClass(
      'widget--missing-channel',
    );
    expect(screen.getByRole('alert')).toHaveTextContent(
      'unknown - Channel not found!',
    );
    expect(container.querySelector('.progress-bar')).toBeInTheDocument();
  });

  it('uses the most severe channel status and includes every error', () => {
    const { container } = renderBase(telemetry(['invalid']), {
      channels: ['test.pressure', 'unknown'],
    });
    expect(container.querySelector('section')).toHaveClass(
      'widget--missing-channel',
    );
    expect(screen.getByRole('alert')).toHaveTextContent(
      'Test pressure - Invalid channel data!',
    );
    expect(screen.getByRole('alert')).toHaveTextContent(
      'unknown - Channel not found!',
    );
  });

  it('renders a fallback for an unregistered widget type', () => {
    const { container } = renderBase(telemetry(['nominal']), {
      componentType: 'undefined',
    });
    expect(screen.getByText('No Content')).toBeInTheDocument();
    expect(container.querySelector('section')).toHaveClass(
      'widget--undefined',
      'widget--active',
    );
  });

  it('treats an empty channel list as an active, uncovered widget', () => {
    const { container } = renderBase(telemetry(), {
      componentType: 'undefined',
      channels: [],
      title: 'Static information',
    });
    expect(screen.getByRole('heading')).toHaveTextContent('Static information');
    expect(container.querySelector('section')).toHaveClass('widget--active');
    expect(screen.getByText('No Content')).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(container.querySelector('.widget__content')).toHaveAttribute(
      'aria-hidden',
      'false',
    );
  });

  it('opens the widget action list at the pointer and shows the available built-in actions', () => {
    renderBase(telemetry(['nominal']));
    const widget = screen.getByRole('region', { name: 'Test pressure' });
    const event = fireEvent.contextMenu(widget, { clientX: 35, clientY: 70 });

    expect(event).toBe(false); // The browser context menu is suppressed.
    const menu = document.querySelector('.dashboard-popup')!;
    expect(menu).toHaveStyle({ top: '70px', left: '35px' });
    expect(within(menu as HTMLElement).getAllByRole('listitem')).toHaveLength(
      4,
    );
    expect(within(menu as HTMLElement).getByText('Hide')).toBeInTheDocument();
    expect(within(menu as HTMLElement).getByText('Remove')).toBeInTheDocument();
    expect(requestOverlay).toHaveBeenCalledWith(expect.any(Function));
  });

  it('hides the selected widget and closes its menu without removing it', () => {
    renderBase(telemetry(['nominal']));
    fireEvent.contextMenu(
      screen.getByRole('region', { name: 'Test pressure' }),
    );
    requestOverlay.mockClear();

    fireEvent.click(screen.getByText('Hide'));

    expect(hide).toHaveBeenCalledOnce();
    expect(hide).toHaveBeenCalledWith('w1');
    expect(updateConfig).not.toHaveBeenCalled();
    expect(screen.queryByText('Hide')).not.toBeInTheDocument();
    expect(requestOverlay).toHaveBeenCalledWith(expect.any(Function));
  });

  it('makes the Hide action available as a keyboard-operable control', () => {
    renderBase(telemetry(['nominal']));
    const widget = screen.getByRole('region', { name: 'Test pressure' });
    widget.focus();
    fireEvent.keyDown(widget, { key: 'F10', shiftKey: true });
    const hideAction = screen.getByRole('button', { name: 'Hide' });
    hideAction.focus();
    expect(document.activeElement).toBe(hideAction);
    fireEvent.click(hideAction);
    expect(hide).toHaveBeenCalledWith('w1');
  });

  it.each([
    { componentType: 'progress-bar', options: ['Gauge', 'Numeric'] },
    { componentType: 'gauge', options: ['Progress Bar', 'Numeric'] },
    { componentType: 'numeric', options: ['Progress Bar', 'Gauge'] },
  ] as const)(
    'offers compatible types other than $componentType',
    ({ componentType, options }) => {
      renderBase(telemetry(['nominal']), { componentType });
      fireEvent.contextMenu(
        screen.getByRole('region', { name: 'Test pressure' }),
      );

      expect(screen.getAllByText(/^Change to /)).toHaveLength(2);
      for (const option of options)
        expect(screen.getByText(`Change to ${option}`)).toBeInTheDocument();
    },
  );

  it.each([
    { channels: ['test.enabled'] },
    { channels: ['test.pressure', 'test.temperature'] },
    { channels: ['unknown'] },
    { channels: [] },
  ])(
    'does not offer a type switch for incompatible channels $channels',
    ({ channels }) => {
      renderBase(telemetry(['nominal']), { channels, title: 'Widget' });
      fireEvent.contextMenu(screen.getByRole('region'));
      expect(screen.queryByText(/^Change to /)).not.toBeInTheDocument();
    },
  );

  it('passes the selected type and preserved range to updateConfig', () => {
    const original = { min: 10, max: 90, major_intervals: 4 };
    renderBase(telemetry(['nominal']), {
      config: original,
      width: 200,
      height: 80,
    });
    fireEvent.contextMenu(
      screen.getByRole('region', { name: 'Test pressure' }),
    );
    requestOverlay.mockClear();

    fireEvent.click(screen.getByText('Change to Gauge'));

    expect(updateConfig).toHaveBeenCalledOnce();
    expect(updateConfig).toHaveBeenCalledWith({
      id: 'w1',
      componentType: 'gauge',
      channels: ['test.pressure'],
      config: { min: 10, max: 90 },
      width: 200,
      height: 80,
      updateConfig,
      requestOverlay,
      hide,
    });
    expect(screen.queryByText('Change to Gauge')).not.toBeInTheDocument();
    expect(requestOverlay).toHaveBeenCalledWith(expect.any(Function));
  });

  it.each([
    [undefined, { min: 0, max: 100 }],
    [{ min: 12 }, { min: 12, max: 100 }],
    [{ max: 75 }, { min: 0, max: 75 }],
    [
      { min: 90, max: 10 },
      { min: 0, max: 100 },
    ],
  ])(
    'parses %j into a valid range when switching to a progress bar',
    (config, expected) => {
      renderBase(telemetry(['nominal']), { componentType: 'numeric', config });
      fireEvent.contextMenu(
        screen.getByRole('region', { name: 'Test pressure' }),
      );
      fireEvent.click(screen.getByText('Change to Progress Bar'));

      expect(updateConfig).toHaveBeenCalledWith(
        expect.objectContaining({
          componentType: 'progress-bar',
          config: expected,
        }),
      );
    },
  );

  it('drops type-specific config when switching to numeric', () => {
    renderBase(telemetry(['nominal']), {
      config: { min: 10, max: 90 },
    });
    fireEvent.contextMenu(
      screen.getByRole('region', { name: 'Test pressure' }),
    );
    fireEvent.click(screen.getByText('Change to Numeric'));

    expect(updateConfig).toHaveBeenCalledWith(
      expect.objectContaining({ componentType: 'numeric', config: {} }),
    );
  });

  it.each([
    ['accepting', true],
    ['cancelling', false],
  ] as const)(
    'closes the menu after %s removal confirmation',
    (_choice, confirmed) => {
      const confirm = vi.spyOn(window, 'confirm').mockReturnValue(confirmed);
      renderBase(telemetry(['nominal']));
      fireEvent.contextMenu(
        screen.getByRole('region', { name: 'Test pressure' }),
      );
      requestOverlay.mockClear();

      fireEvent.click(screen.getByText('Remove'));

      expect(confirm).toHaveBeenCalledWith(
        'Are you sure you want to remove this widget?\n\nYou can always "Hide" the widget so you can quickly show it again when you need it.',
      );
      expect(screen.queryByText('Remove')).not.toBeInTheDocument();
      expect(requestOverlay).toHaveBeenCalledWith(expect.any(Function));
      if (confirmed) expect(updateConfig).toHaveBeenCalledOnce();
      else expect(updateConfig).not.toHaveBeenCalled();
      if (confirmed) expect(updateConfig).toHaveBeenCalledWith();
    },
  );
});
