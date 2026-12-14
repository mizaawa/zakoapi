import { computed } from 'vue'

export function useChartTheme() {
  // Match the app's light-only brand palette, including stale dark preferences.
  return {
    // Slices are separated by the card paper color, so a donut reads as flat
    // segments on the page instead of a gold-outlined disc.
    distributionBorderColor: computed(() => '#fffef8'),
    distributionHoverBorderColor: computed(() => '#fffef8')
  }
}
