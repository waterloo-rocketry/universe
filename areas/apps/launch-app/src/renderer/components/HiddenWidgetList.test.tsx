import { fireEvent, render, screen, within } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import HiddenWidgetList from './HiddenWidgetList';
import type { gridItem } from '../Layout';

const item = (
  id: string,
  title?: string,
  signalId = ['test.pressure'],
): gridItem => ({
  id,
  x: 0,
  y: 0,
  w: 1,
  h: 1,
  widgetConfig: {
    kind: 'progress-bar',
    title,
    signalId,
    config: { min: 0, max: 100 },
  },
});

describe('HiddenWidgetList', () => {
  it('appears only when widgets are hidden', () => {
    const { rerender } = render(
      <HiddenWidgetList hidden={[]} show={vi.fn()} />,
    );
    expect(screen.queryByText('Hidden Widgets')).not.toBeInTheDocument();
    rerender(<HiddenWidgetList hidden={[item('pressure')]} show={vi.fn()} />);
    expect(screen.getByText('Hidden Widgets')).toBeInTheDocument();
  });

  it('shows saved title, widget type, raw channel IDs, and restores the selected item', () => {
    const show = vi.fn();
    const selected = item('pressure', 'Pressure', ['unknown.signal']);
    render(<HiddenWidgetList hidden={[selected]} show={show} />);
    fireEvent.click(screen.getByText('Hidden Widgets'));
    const row = screen.getByRole('row', {
      name: /Pressure Progress Bar unknown.signal Show/,
    });
    fireEvent.click(within(row).getByRole('button', { name: 'Show Pressure' }));
    expect(show).toHaveBeenCalledExactlyOnceWith(selected);
  });

  it('truncates long channel text while keeping the full IDs in the title', () => {
    const channel = 'a-very-long-channel-identifier-for-testing';
    render(
      <HiddenWidgetList
        hidden={[item('long', 'Long', [channel])]}
        show={vi.fn()}
      />,
    );
    fireEvent.click(screen.getByText('Hidden Widgets'));
    expect(screen.getByTitle(channel)).toHaveTextContent(
      `${channel.slice(0, 30)}...`,
    );
  });

  it('gives untitled widgets distinct show controls', () => {
    render(<HiddenWidgetList hidden={[item('a'), item('b')]} show={vi.fn()} />);
    fireEvent.click(screen.getByText('Hidden Widgets'));
    const labels = screen
      .getAllByRole('button')
      .map((button) => button.getAttribute('aria-label'));
    expect(new Set(labels).size).toBe(2);
    expect(labels).not.toContain('Show undefined');
  });
});
