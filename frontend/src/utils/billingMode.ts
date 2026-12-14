import { BILLING_MODE_TOKEN, BILLING_MODE_PER_REQUEST, BILLING_MODE_IMAGE, BILLING_MODE_VIDEO, BILLING_MODE_VIDEO_PER_REQUEST, isVideoMode } from '@/constants/channel'
export { BILLING_MODE_TOKEN, BILLING_MODE_PER_REQUEST, BILLING_MODE_IMAGE, BILLING_MODE_VIDEO, BILLING_MODE_VIDEO_PER_REQUEST }

export function getBillingModeLabel(mode: string | null | undefined, t: (key: string) => string): string {
  switch (mode) {
    case BILLING_MODE_PER_REQUEST: return t('admin.usage.billingModePerRequest')
    case BILLING_MODE_IMAGE: return t('admin.usage.billingModeImage')
    case BILLING_MODE_VIDEO: return t('admin.usage.billingModeVideo')
    case BILLING_MODE_VIDEO_PER_REQUEST: return t('admin.usage.billingModeVideoPerRequest')
    default: return t('admin.usage.billingModeToken')
  }
}

export function getBillingModeBadgeClass(mode: string | null | undefined): string {
  switch (mode) {
    // Muted warm tints that sit on the cream console instead of bright UI blues.
    case BILLING_MODE_PER_REQUEST: return 'bg-[#f3eefb] text-[#5b4a86]'
    case BILLING_MODE_IMAGE: return 'bg-[#fbeff0] text-[#8a3c4a]'
    case BILLING_MODE_VIDEO_PER_REQUEST:
    case BILLING_MODE_VIDEO: return 'bg-primary-50 text-primary-700'
    default: return 'bg-[#eef3f8] text-[#2f5577]'
  }
}

interface ImageBillingRow {
  image_count: number
  billing_mode?: string | null
  total_cost: number
}

export function isImageUsage(row: Pick<ImageBillingRow, 'image_count' | 'billing_mode'> | null | undefined): boolean {
  return (row?.image_count ?? 0) > 0 && row?.billing_mode !== BILLING_MODE_TOKEN && !isVideoMode(row?.billing_mode)
}

export function getDisplayBillingMode(row: Pick<ImageBillingRow, 'billing_mode' | 'image_count'> | null | undefined): string | null | undefined {
  if ((row?.image_count ?? 0) > 0 && !row?.billing_mode) {
    return BILLING_MODE_IMAGE
  }
  return row?.billing_mode
}

export function imageUnitPrice(row: Pick<ImageBillingRow, 'image_count' | 'total_cost'> | null): number {
  if (!row || row.image_count <= 0) return 0
  const total = row.total_cost ?? 0
  const price = total / row.image_count
  return Number.isFinite(price) ? price : 0
}
