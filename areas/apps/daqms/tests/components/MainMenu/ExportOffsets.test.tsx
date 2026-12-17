import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MainMenu } from '@/components/MainMenu'
import { useDashboardStore } from '@/store/dashboardStore'
import { renderWithOmnibus } from 'tests/fixtures/omnibusContext'
import { createGraphConfig } from '@/store/dashboardStore/utils'

// jsdom has no object URLs or file downloads, so capture what the browser would save.
function captureDownloads() {
    const downloads: { filename: string; blob: Blob }[] = []
    const blobsByUrl = new Map<string, Blob>()
    URL.createObjectURL = (blob: Blob) => {
        const url = `blob:test/${blobsByUrl.size}`
        blobsByUrl.set(url, blob)
        return url
    }
    URL.revokeObjectURL = () => {}
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function (
        this: HTMLAnchorElement
    ) {
        downloads.push({
            filename: this.download,
            blob: blobsByUrl.get(this.href)!,
        })
    })
    return downloads
}

// jsdom's Blob has no text(), but its FileReader can read one.
function readBlobText(blob: Blob): Promise<string> {
    return new Promise((resolve, reject) => {
        const reader = new FileReader()
        reader.onload = () => resolve(reader.result as string)
        reader.onerror = () => reject(reader.error)
        reader.readAsText(blob)
    })
}

async function exportOffsets() {
    renderWithOmnibus(<MainMenu />)
    await userEvent.click(screen.getByLabelText('Open main menu'))
    await userEvent.click(screen.getByText('Export Offsets CSV'))
}

describe('ExportOffsets', () => {
    let downloads: ReturnType<typeof captureDownloads>

    beforeEach(() => {
        useDashboardStore.setState({ graphConfigs: [], addDataOpen: false })
        downloads = captureDownloads()
    })

    afterEach(() => {
        vi.restoreAllMocks()
    })

    it('downloads the offset of every graph as a CSV file', async () => {
        useDashboardStore.setState({
            graphConfigs: [
                createGraphConfig({
                    channelName: 'Ch1',
                    title: 'Ox Fill',
                    titleColor: 'text-foreground',
                    offset: -12.5,
                    graphType: 'Graph',
                    displayedHistory: '30s',
                }),
            ],
        })

        await exportOffsets()

        expect(downloads).toHaveLength(1)
        expect(downloads[0].filename).toBe('daqms-offsets.csv')
        expect(downloads[0].blob.type).toBe('text/csv')
        expect(await readBlobText(downloads[0].blob)).toBe(
            'channelName,title,offset\r\nCh1,Ox Fill,-12.5'
        )
    })

    it('downloads a header-only file for an empty dashboard', async () => {
        await exportOffsets()

        expect(await readBlobText(downloads[0].blob)).toBe(
            'channelName,title,offset'
        )
    })
})
