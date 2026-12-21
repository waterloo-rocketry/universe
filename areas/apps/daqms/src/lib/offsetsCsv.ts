import type { GraphConfig } from '@/store/dashboardStore/types'

const HEADER = ['channelName', 'title', 'offset']

// RFC 4180: quote fields containing a comma, quote or line break; double inner quotes.
function escapeCsvField(field: string): string {
    return /[",\r\n]/.test(field) ? `"${field.replaceAll('"', '""')}"` : field
}

export function graphOffsetsToCsv(graphConfigs: GraphConfig[]): string {
    const rows = graphConfigs.map((config) => [
        config.channelName,
        config.title,
        String(config.offset),
    ])
    return [HEADER, ...rows]
        .map((row) => row.map(escapeCsvField).join(','))
        .join('\r\n')
}
