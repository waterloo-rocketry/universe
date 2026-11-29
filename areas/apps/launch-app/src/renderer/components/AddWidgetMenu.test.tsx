import { act, fireEvent, render, screen, within } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { AddWidgetMenu } from './AddWidgetMenu';
import { TelemetryMonitor } from './TelemetryMonitor';
import { getMockFixture, MOCK_SIGNALS } from '../data/mock/fixtures';
import { TestEventSource } from '../test/event-source';

describe('AddWidgetMenu', () => {
  it('disables Add until a channel is ticked', () => {
    render(<AddWidgetMenu signals={MOCK_SIGNALS} onAdd={() => {}} />);
    const add = screen.getByRole('button', { name: 'Add widget' });
    expect(add).toBeDisabled();
    fireEvent.click(screen.getByLabelText('Test pressure'));
    expect(add).toBeEnabled();
    fireEvent.click(screen.getByLabelText('Test pressure'));
    expect(add).toBeDisabled();
  });

  it('sends the chosen type and channels', () => {
    const onAdd = vi.fn();
    render(<AddWidgetMenu signals={MOCK_SIGNALS} onAdd={onAdd} />);
    fireEvent.change(screen.getByLabelText('Widget type'), {
      target: { value: 'gauge' },
    });
    fireEvent.click(screen.getByLabelText('Test pressure'));
    fireEvent.click(screen.getByLabelText('Test temperature'));
    fireEvent.click(screen.getByRole('button', { name: 'Add widget' }));
    expect(onAdd).toHaveBeenCalledWith('gauge', [
      'test.pressure',
      'test.temperature',
    ]);
  });

  it('adds the widget to an empty dashboard grid', () => {
    const { container } = render(<TelemetryMonitor url="/test-api/events" />);
    const events = TestEventSource.instances[0];
    act(() => events.signals(MOCK_SIGNALS));
    act(() => events.frame(getMockFixture()));
    expect(container.querySelector('.dashboard-cell')).toBeNull();

    const menu = screen.getByRole('group', { name: 'Channels' });
    fireEvent.click(within(menu).getByLabelText('Test pressure'));
    fireEvent.click(screen.getByRole('button', { name: 'Add widget' }));

    expect(container.querySelectorAll('.dashboard-cell')).toHaveLength(1);
    expect(
      screen.getByRole('region', { name: /Test pressure/ }),
    ).toBeInTheDocument();
  });
});
