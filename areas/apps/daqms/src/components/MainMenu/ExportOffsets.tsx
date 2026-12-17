import { Download } from 'lucide-react'
import { DropdownMenuItem } from '@/components/ui/dropdown-menu'
import { graphOffsetsToCsv } from '@/lib/offsetsCsv'
import { useDashboardStore } from '@/store/dashboardStore'

const OFFSETS_CSV_FILENAME = 'daqms-offsets.csv'

function downloadOffsetsCsv() {
    const csv = graphOffsetsToCsv(useDashboardStore.getState().graphConfigs)
    const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv' }))
    const link = document.createElement('a')
    link.href = url
    link.download = OFFSETS_CSV_FILENAME
    link.click()
    // Revoke on the next tick so the browser has started reading the Blob.
    setTimeout(() => URL.revokeObjectURL(url))
}

export function ExportOffsets() {
    return (
        <DropdownMenuItem
            className="cursor-pointer py-2 text-sm"
            onSelect={downloadOffsetsCsv}
        >
            <Download />
            Export Offsets CSV
        </DropdownMenuItem>
    )
}
