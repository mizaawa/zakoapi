<template>
  <div
    class="pagination-shell flex items-center justify-between px-4 py-3 sm:px-6"
    :class="{ 'gap-3': isPicker }"
    data-testid="pagination-shell"
  >
    <!-- Picker pagination: previous, a dropdown that lists every page, next — on phones and desktops alike. -->
    <nav
      v-if="isPicker"
      class="pagination-picker sm:order-last"
      :aria-label="t('pagination.choosePage')"
      data-testid="pagination-picker"
    >
      <button
        type="button"
        @click="goToPage(page - 1)"
        :disabled="page <= 1"
        class="pagination-button pagination-step"
        data-testid="pagination-previous"
      >
        <Icon name="chevronLeft" size="sm" class="pagination-step-icon" />
        <span>{{ t('pagination.previous') }}</span>
      </button>
      <PagePicker
        :page="page"
        :total-pages="totalPages"
        :total-is-exact="totalIsExact"
        @select="goToPage"
      />
      <button
        type="button"
        @click="goToPage(page + 1)"
        :disabled="page >= totalPages"
        class="pagination-button pagination-step"
        data-testid="pagination-next"
      >
        <span>{{ t('pagination.next') }}</span>
        <Icon name="chevronRight" size="sm" class="pagination-step-icon" />
      </button>
    </nav>

    <div v-else class="flex flex-1 items-center justify-between sm:hidden">
      <!-- Mobile pagination -->
      <button
        type="button"
        @click="goToPage(page - 1)"
        :disabled="page === 1"
        class="pagination-button relative inline-flex items-center px-4 text-sm font-medium"
      >
        {{ t('pagination.previous') }}
      </button>
      <span class="pagination-copy text-sm">
        {{ t('pagination.pageOf', { page, total: totalPagesDisplay }) }}
      </span>
      <button
        type="button"
        @click="goToPage(page + 1)"
        :disabled="page === totalPages"
        class="pagination-button relative ml-3 inline-flex items-center px-4 text-sm font-medium"
      >
        {{ t('pagination.next') }}
      </button>
    </div>

    <div class="hidden sm:flex sm:flex-1 sm:flex-wrap sm:items-center sm:justify-between sm:gap-3">
      <!-- Desktop pagination info; wraps on narrow tablets instead of pushing the page sideways. -->
      <div class="flex flex-wrap items-center gap-x-4 gap-y-2">
        <p class="pagination-copy text-sm">
          {{ t('pagination.showing') }}
          <span class="font-medium">{{ fromItem }}</span>
          {{ t('pagination.to') }}
          <span class="font-medium">{{ toItem }}</span>
          {{ t('pagination.of') }}
          <span class="font-medium">{{ totalDisplay }}</span>
          {{ t('pagination.results') }}
        </p>

        <!-- Page size selector -->
        <div v-if="showPageSizeSelector" class="flex items-center space-x-2">
          <span class="pagination-copy text-sm"
            >{{ t('pagination.perPage') }}:</span
          >
          <div class="page-size-select w-20">
            <Select
              :model-value="pageSize"
              :options="pageSizeSelectOptions"
              @update:model-value="handlePageSizeChange"
            />
          </div>
        </div>

        <div v-if="showJump" class="pagination-jump flex items-center space-x-2">
          <span class="pagination-copy text-sm">{{ t('pagination.jumpTo') }}</span>
          <input
            v-model="jumpPage"
            type="number"
            min="1"
            :max="totalPages"
            class="input w-20 text-sm"
            :placeholder="t('pagination.jumpPlaceholder')"
            :aria-label="t('pagination.jumpTo')"
            @keyup.enter="submitJump"
          />
          <button type="button" class="btn btn-secondary btn-sm" @click="submitJump">
            {{ t('pagination.jumpAction') }}
          </button>
        </div>
      </div>

      <!-- Desktop pagination buttons -->
      <nav
        v-if="!isPicker"
        class="relative z-0 inline-flex flex-wrap items-center gap-1"
        aria-label="Pagination"
      >
        <!-- Previous button -->
        <button
          type="button"
          @click="goToPage(page - 1)"
          :disabled="page === 1"
          class="pagination-button pagination-square relative inline-flex items-center justify-center text-sm font-medium"
          :aria-label="t('pagination.previous')"
        >
          <Icon name="chevronLeft" size="md" />
        </button>

        <!-- Page numbers -->
        <button
          v-for="(pageNum, index) in visiblePages"
          :key="`${pageNum}-${index}`"
          type="button"
          @click="typeof pageNum === 'number' && goToPage(pageNum)"
          :disabled="typeof pageNum !== 'number'"
          :class="[
            'pagination-page pagination-square relative inline-flex items-center justify-center text-sm font-medium',
            pageNum === page
              ? 'control-selected pagination-page-active z-10'
              : typeof pageNum === 'number'
                ? 'pagination-page-idle'
                : 'pagination-page-gap',
          ]"
          :aria-label="
            typeof pageNum === 'number' ? t('pagination.goToPage', { page: pageNum }) : undefined
          "
          :aria-current="pageNum === page ? 'page' : undefined"
        >
          {{ pageNum }}
        </button>

        <!-- Next button -->
        <button
          type="button"
          @click="goToPage(page + 1)"
          :disabled="page === totalPages"
          class="pagination-button pagination-square relative inline-flex items-center justify-center text-sm font-medium"
          :aria-label="t('pagination.next')"
        >
          <Icon name="chevronRight" size="md" />
        </button>
      </nav>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Icon from '@/components/icons/Icon.vue'
import PagePicker from './PagePicker.vue'
import Select from './Select.vue'
import { getConfiguredTablePageSizeOptions, normalizeTablePageSize } from '@/utils/tablePreferences'
import { setPersistedPageSize } from '@/composables/usePersistedPageSize'

const { t } = useI18n()

interface Props {
  total: number
  totalIsExact?: boolean
  page: number
  pageSize: number
  pageSizeOptions?: number[]
  showPageSizeSelector?: boolean
  showJump?: boolean
  /** "picker" swaps the numbered buttons for previous / page dropdown / next. */
  variant?: 'numbers' | 'picker'
}

interface Emits {
  (e: 'update:page', page: number): void
  (e: 'update:pageSize', pageSize: number): void
}

const props = withDefaults(defineProps<Props>(), {
  totalIsExact: true,
  pageSizeOptions: () => getConfiguredTablePageSizeOptions(),
  showPageSizeSelector: true,
  showJump: false,
  variant: 'numbers'
})

const emit = defineEmits<Emits>()

const isPicker = computed(() => props.variant === 'picker')
const totalPages = computed(() => Math.ceil(props.total / props.pageSize))
const totalDisplay = computed(() => props.totalIsExact ? props.total : `${props.total}+`)
const totalPagesDisplay = computed(() => props.totalIsExact ? totalPages.value : `${totalPages.value}+`)

const fromItem = computed(() => {
  if (props.total === 0) return 0
  return (props.page - 1) * props.pageSize + 1
})

const toItem = computed(() => {
  const to = props.page * props.pageSize
  return to > props.total ? props.total : to
})

const pageSizeSelectOptions = computed(() => {
  const options = Array.from(
    new Set([
      ...getConfiguredTablePageSizeOptions(),
      normalizeTablePageSize(props.pageSize)
    ])
  ).sort((a, b) => a - b)

  return options.map((size) => ({
    value: size,
    label: String(size)
  }))
})

const jumpPage = ref('')

const visiblePages = computed(() => {
  const pages: (number | string)[] = []
  const maxVisible = 7
  const total = totalPages.value

  if (total <= maxVisible) {
    // Show all pages if total is small
    for (let i = 1; i <= total; i++) {
      pages.push(i)
    }
  } else {
    // Always show first page
    pages.push(1)

    const start = Math.max(2, props.page - 2)
    const end = Math.min(total - 1, props.page + 2)

    // Add ellipsis before if needed
    if (start > 2) {
      pages.push('...')
    }

    // Add middle pages
    for (let i = start; i <= end; i++) {
      pages.push(i)
    }

    // Add ellipsis after if needed
    if (end < total - 1) {
      pages.push('...')
    }

    // Always show last page
    pages.push(total)
  }

  return pages
})

const goToPage = (newPage: number) => {
  if (newPage >= 1 && newPage <= totalPages.value && newPage !== props.page) {
    emit('update:page', newPage)
  }
}

const handlePageSizeChange = (value: string | number | boolean | null) => {
  if (value === null || typeof value === 'boolean') return
  const newPageSize = normalizeTablePageSize(typeof value === 'string' ? parseInt(value, 10) : value)
  setPersistedPageSize(newPageSize)
  emit('update:pageSize', newPageSize)
}

const submitJump = () => {
  const value = jumpPage.value.trim()
  if (!value) return
  const pageNum = Number.parseInt(value, 10)
  if (Number.isNaN(pageNum)) return
  const nextPage = Math.min(Math.max(pageNum, 1), totalPages.value)
  jumpPage.value = ''
  goToPage(nextPage)
}
</script>

<style scoped>
/* A standalone paper bar with the soft panel shadow, never a strip glued to
 * the bottom of a list. */
.pagination-shell {
  border: 0;
  border-radius: 1.25rem;
  background: var(--md-sys-color-surface);
  box-shadow: var(--theme-elevation-1);
  color: var(--md-sys-color-on-surface);
}

.pagination-copy {
  color: var(--md-sys-color-on-surface-variant);
}

/* Previous, next and idle page numbers rest on the shared control fill; the
 * current page is the ink selected pill (.control-selected). */
.pagination-button,
.pagination-page {
  height: 2.25rem;
  border: 0;
  border-radius: 999px;
  transition: background-color 160ms ease, color 160ms ease;
}

.pagination-square {
  min-width: 2.25rem;
  padding: 0 0.625rem;
}

.pagination-button,
.pagination-page-idle {
  background: var(--control-surface);
  color: var(--md-sys-color-on-surface);
}

.pagination-button:hover:not(:disabled),
.pagination-page-idle:hover {
  background: var(--control-hover);
}

.pagination-button:disabled {
  cursor: not-allowed;
  opacity: 0.5;
}

.pagination-page-active {
  font-weight: 600;
}

.pagination-page-gap {
  min-width: 1.5rem;
  padding: 0;
  background: transparent;
  color: var(--md-sys-color-on-surface-variant);
  cursor: default;
}

.page-size-select :deep(.select-trigger) {
  height: 2.25rem;
  padding: 0 0.625rem 0 0.875rem;
  border-radius: 999px;
  font-size: 0.875rem;
}

.pagination-jump :deep(.input) {
  height: 2.25rem;
  padding-top: 0;
  padding-bottom: 0;
  border-radius: 999px;
}

/* Phones: previous and next hug the edges with the page picker centred between them. */
.pagination-picker {
  display: grid;
  width: 100%;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
  align-items: center;
  gap: 0.5rem;
}

.pagination-picker > :first-child {
  justify-self: start;
}

.pagination-picker > :last-child {
  justify-self: end;
}

.pagination-step {
  display: inline-flex;
  height: 2.5rem;
  max-width: 100%;
  align-items: center;
  justify-content: center;
  gap: 0.25rem;
  padding: 0 0.875rem;
  font-size: 0.875rem;
  font-weight: 500;
  white-space: nowrap;
}

/* Phones keep plain words so five-digit page numbers still fit; arrows join them once the bar has room. */
.pagination-step-icon {
  display: none;
}

@media (max-width: 359.98px) {
  .pagination-picker {
    gap: 0.375rem;
  }

  .pagination-step {
    padding: 0 0.5rem;
  }
}

/* Touch targets grow on phones; the picker steps keep the page picker's height. */
@media (max-width: 639px), (pointer: coarse) {
  .pagination-button:not(.pagination-step),
  .pagination-page {
    height: 2.75rem;
  }

  .pagination-square {
    min-width: 2.75rem;
  }
}

@media (min-width: 640px) {
  .pagination-picker {
    display: flex;
    width: auto;
    flex: none;
  }

  .pagination-step-icon {
    display: block;
  }
}
</style>
