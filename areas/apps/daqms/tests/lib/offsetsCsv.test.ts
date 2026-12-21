import { describe, it, expect } from 'vitest'
import { graphOffsetsToCsv } from '@/lib/offsetsCsv'
import { createGraphConfig } from '@/store/dashboardStore/utils'

function graph(channelName: string, title: string, offset: number) {
    return createGraphConfig({
        channelName,
        title,
        offset,
        titleColor: 'text-foreground',
        graphType: 'Graph',
        displayedHistory: '30s',
    })
}

describe('graphOffsetsToCsv', () => {
    it('returns only the header row for an empty dashboard', () => {
        expect(graphOffsetsToCsv([])).toBe('channelName,title,offset')
    })

    it('writes one CRLF-separated row per graph in dashboard order', () => {
        const csv = graphOffsetsToCsv([
            graph('Ch1', 'Ox Fill', -20),
            graph('Ch2', 'Fuel Tank', 0.33),
        ])

        expect(csv).toBe(
            'channelName,title,offset\r\nCh1,Ox Fill,-20\r\nCh2,Fuel Tank,0.33'
        )
    })

    it.each([
        ['a comma', 'Tank 1, top', '"Tank 1, top"'],
        ['a double quote', 'The "big" one', '"The ""big"" one"'],
        ['a line break', 'Line 1\nLine 2', '"Line 1\nLine 2"'],
    ])('quotes a title that contains %s', (_, title, expectedField) => {
        const csv = graphOffsetsToCsv([graph('Ch1', title, 5)])

        expect(csv).toBe(`channelName,title,offset\r\nCh1,${expectedField},5`)
    })
})
