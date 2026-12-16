<template>
  <aside class="sidebar" :class="{ 'sidebar-open': mobileOpen }">
    <div class="sidebar-panel">
      <!-- Brand: its own tinted block, so it never merges with the list scrolling below it. -->
      <div class="sidebar-brand" data-testid="sidebar-brand">
        <router-link
          :to="homePath"
          class="sidebar-logo"
          tabindex="-1"
          aria-hidden="true"
          @click="handleMenuItemClick"
        >
          <img v-if="settingsLoaded" :src="siteLogo || '/logo.svg'" alt="" class="sidebar-logo-image" />
        </router-link>
        <div class="sidebar-brand-text">
          <router-link :to="homePath" class="sidebar-brand-title" @click="handleMenuItemClick">
            {{ siteName }}
          </router-link>
          <VersionBadge :version="siteVersion" />
        </div>
      </div>

      <nav
        ref="sidebarNavRef"
        class="sidebar-nav scrollbar-hide"
        :class="{ 'has-fade-top': scrollFade.top, 'has-fade-bottom': scrollFade.bottom }"
        @scroll.passive="updateScrollFade"
      >
        <!-- The track and the ink block get their state classes and geometry from script, never from bindings. -->
        <div ref="navTrackRef" class="sidebar-track">
          <!-- Ink that slides from the previous active row to the new one, then hands back to the row. -->
          <span
            ref="indicatorRef"
            class="sidebar-indicator"
            aria-hidden="true"
            @transitionend="onIndicatorTransitionEnd"
          ></span>

          <!-- Administrators only: the section is not rendered at all for other users. -->
          <div v-if="isAdmin" class="sidebar-section admin-panel">
            <button
              type="button"
              class="sidebar-section-toggle admin-panel-toggle"
              :class="{ 'has-active': !adminPanelExpanded && adminSectionHasActive }"
              :aria-expanded="adminPanelExpanded"
              aria-controls="sidebar-admin-rows"
              @click="toggleAdminPanel"
            >
              <span id="sidebar-admin-label" class="sidebar-section-name">{{ t('nav.adminPanel') }}</span>
              <span class="sidebar-section-marker" aria-hidden="true"></span>
              <ChevronDownIcon class="sidebar-chevron" :class="{ 'is-open': adminPanelExpanded }" aria-hidden="true" />
            </button>
            <div
              id="sidebar-admin-rows"
              class="sidebar-collapsible admin-panel-section"
              :class="{ 'is-open': adminPanelExpanded }"
              :inert="!adminPanelExpanded || undefined"
            >
              <div class="sidebar-collapsible-inner">
                <div class="sidebar-rows" role="group" aria-labelledby="sidebar-admin-label">
                  <template v-for="item in adminNavItems" :key="item.path">
                    <!-- Expandable group -->
                    <div v-if="item.children?.length" class="sidebar-group">
                      <button
                        type="button"
                        class="sidebar-link sidebar-group-toggle"
                        :class="{ 'is-current': isGroupActive(item) }"
                        :aria-expanded="isGroupExpanded(item)"
                        :aria-controls="groupId(item)"
                        @click="handleGroupClick(item)"
                      >
                        <component :is="item.icon" class="sidebar-link-icon" />
                        <span class="sidebar-link-label">{{ item.label }}</span>
                        <ChevronDownIcon
                          class="sidebar-chevron"
                          :class="{ 'is-open': isGroupExpanded(item) }"
                          aria-hidden="true"
                        />
                      </button>
                      <div
                        :id="groupId(item)"
                        class="sidebar-collapsible"
                        :class="{ 'is-open': isGroupExpanded(item) }"
                        :inert="!isGroupExpanded(item) || undefined"
                      >
                        <div class="sidebar-collapsible-inner">
                          <div class="sidebar-children">
                            <router-link
                              v-for="child in item.children"
                              :key="child.path"
                              :to="child.path"
                              class="sidebar-link sidebar-link-child"
                              :class="{ 'sidebar-link-active': route.path === child.path }"
                              :data-nav-path="child.path"
                              @click="handleMenuItemClick"
                              @mouseenter="warmNavItem(child)"
                              @focus="warmNavItem(child)"
                              @touchstart.passive="warmNavItem(child)"
                            >
                              <component :is="child.icon" class="sidebar-link-icon" />
                              <span class="sidebar-link-label">{{ child.label }}</span>
                            </router-link>
                          </div>
                        </div>
                      </div>
                    </div>
                    <!-- Plain item -->
                    <component
                      :is="item.openInNewWindow ? 'a' : 'router-link'"
                      v-else
                      v-bind="navLinkAttrs(item)"
                      class="sidebar-link"
                      :class="{ 'sidebar-link-active': isActive(item.path) }"
                      :data-nav-path="item.path"
                      @click="handleMenuItemClick"
                      @mouseenter="warmNavItem(item)"
                      @focus="warmNavItem(item)"
                      @touchstart.passive="warmNavItem(item)"
                    >
                      <component :is="item.icon" class="sidebar-link-icon" />
                      <span class="sidebar-link-label">{{ item.label }}</span>
                    </component>
                  </template>
                </div>
              </div>
            </div>
          </div>

          <!-- Personal menu. Administrators in simple mode still get their authorized payment links. -->
          <div v-if="showPersonalSection" class="sidebar-section personal-panel-section">
            <div id="sidebar-personal-label" class="sidebar-section-label">{{ t('nav.myAccount') }}</div>
            <div class="sidebar-rows" role="group" aria-labelledby="sidebar-personal-label">
              <component
                :is="item.openInNewWindow ? 'a' : 'router-link'"
                v-for="item in personalRows"
                :key="item.path"
                v-bind="navLinkAttrs(item)"
                class="sidebar-link"
                :class="{ 'sidebar-link-active': isActive(item.path) }"
                :data-nav-path="item.path"
                @click="handleMenuItemClick"
                @mouseenter="warmNavItem(item)"
                @focus="warmNavItem(item)"
                @touchstart.passive="warmNavItem(item)"
              >
                <component :is="item.icon" class="sidebar-link-icon" />
                <span class="sidebar-link-label">{{ item.label }}</span>
                <span v-if="item.badge" class="sidebar-exclusive-badge">{{ item.badge }}</span>
              </component>
            </div>
          </div>
        </div>
      </nav>
    </div>
  </aside>

  <!-- Mobile scrim -->
  <Transition name="sidebar-scrim">
    <div
      v-if="mobileOpen"
      class="mobile-sidebar-backdrop fixed inset-0 z-40 lg:hidden"
      @click="closeMobile"
    ></div>
  </Transition>
</template>

<script lang="ts">
/** Geometry of a nav row, relative to the scrolling track. */
interface RowRect {
  x: number
  y: number
  width: number
  height: number
}

// Every console page renders its own AppLayout, so the sidebar re-mounts on each
// navigation. The outgoing instance records which row was active and where; the
// incoming one slides the ink from that row to the new active row.
let lastActiveRow: { path: string; rect: RowRect; at: number } | null = null
</script>

<script setup lang="ts">
import { computed, h, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAdminSettingsStore, useAppStore, useAuthStore } from '@/stores'
import { usePaymentAccessStore } from '@/stores/paymentAccess'
import VersionBadge from '@/components/common/VersionBadge.vue'
import Icon from '@/components/icons/Icon.vue'
import { sanitizeUrl } from '@/utils/url'
import { FeatureFlags, makeSidebarFlag } from '@/utils/featureFlags'
import { warmRoutePath, warmRoutePathsWhenIdle } from '@/router/warmRoute'
import { useBatchImageAccess } from '@/composables/useBatchImageAccess'

interface NavItem {
  path: string
  label: string
  badge?: string
  icon: unknown
  hideInSimpleMode?: boolean
  openInNewWindow?: boolean
  children?: NavItem[]
  /**
   * When true, the parent item only toggles the expand/collapse state and
   * does NOT navigate to its `path`. The `path` is purely a stable key.
   */
  expandOnly?: boolean
  /**
   * 可选的功能开关 getter。返回 false 时菜单项被隐藏；返回 undefined/true 时显示。
   * 宽容策略（undefined → 显示）避免 public settings 未加载完成时菜单闪烁消失。
   * Getter 里访问的 reactive 来源（store / composable）会被 computed 自动追踪，
   * 开关切换时菜单自动更新。
   */
  featureFlag?: () => boolean | undefined
}

// applyFeatureFlags 递归过滤掉 featureFlag() === false 的节点（含子节点）。
// 使用 `!== false` 宽容语义：undefined（设置未加载）或 true 都视为显示。
function applyFeatureFlags(items: NavItem[]): NavItem[] {
  const out: NavItem[] = []
  for (const item of items) {
    if (item.featureFlag && item.featureFlag() === false) continue
    if (item.children) {
      out.push({ ...item, children: applyFeatureFlags(item.children) })
    } else {
      out.push(item)
    }
  }
  return out
}

const { t } = useI18n()

const route = useRoute()
const router = useRouter()
const appStore = useAppStore()
const authStore = useAuthStore()
const adminSettingsStore = useAdminSettingsStore()
const { canUseBatchImage, refreshBatchImageAccess } = useBatchImageAccess()

const mobileOpen = computed(() => appStore.mobileOpen)
const isAdmin = computed(() => authStore.isAdmin)
const sidebarNavRef = ref<HTMLElement | null>(null)
const navTrackRef = ref<HTMLElement | null>(null)
const indicatorRef = ref<HTMLElement | null>(null)
const adminPanelStorageKey = 'sub2api-admin-panel-expanded'
const adminPanelExpanded = ref(localStorage.getItem(adminPanelStorageKey) === 'true')

const homePath = computed(() => (isAdmin.value ? '/admin/dashboard' : '/dashboard'))

// Track which parent nav groups are expanded
const expandedGroups = ref<Set<string>>(new Set())

// Soft fade masks at whichever scroll edge still has hidden rows.
const scrollFade = reactive({ top: false, bottom: false })

// Site settings from appStore (cached, no flicker)
const siteName = computed(() => appStore.siteName)
const siteLogo = computed(() => sanitizeUrl(appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const siteVersion = computed(() => appStore.siteVersion)
const settingsLoaded = computed(() => appStore.publicSettingsLoaded)

// SVG Icon Components
const DashboardIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M3.75 6A2.25 2.25 0 016 3.75h2.25A2.25 2.25 0 0110.5 6v2.25a2.25 2.25 0 01-2.25 2.25H6a2.25 2.25 0 01-2.25-2.25V6zM3.75 15.75A2.25 2.25 0 016 13.5h2.25a2.25 2.25 0 012.25 2.25V18a2.25 2.25 0 01-2.25 2.25H6A2.25 2.25 0 013.75 18v-2.25zM13.5 6a2.25 2.25 0 012.25-2.25H18A2.25 2.25 0 0120.25 6v2.25A2.25 2.25 0 0118 10.5h-2.25a2.25 2.25 0 01-2.25-2.25V6zM13.5 15.75a2.25 2.25 0 012.25-2.25H18a2.25 2.25 0 012.25 2.25V18A2.25 2.25 0 0118 20.25h-2.25A2.25 2.25 0 0113.5 18v-2.25z'
        })
      ]
    )
}

const OperationsIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M5.25 6.75h12.375a2.625 2.625 0 012.625 2.625v8.25a2.625 2.625 0 01-2.625 2.625H6.375a2.625 2.625 0 01-2.625-2.625V7.5a2.25 2.25 0 012.25-2.25h11.25M3.75 9h16.5'
        }),
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M14.25 12.75h6v4.5h-6a2.25 2.25 0 010-4.5zM16.5 15h.008v.008H16.5V15z'
        })
      ]
    )
}

const UpstreamIcon = {
  render: () => h('svg', { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' }, [
    h('path', { 'stroke-linecap': 'round', 'stroke-linejoin': 'round', d: 'M3.75 7.5h6m4.5 0h6M3.75 16.5h6m4.5 0h6M9.75 5.25v4.5m4.5 4.5v4.5M3.75 3.75h16.5a1.5 1.5 0 011.5 1.5v13.5a1.5 1.5 0 01-1.5 1.5H3.75a1.5 1.5 0 01-1.5-1.5V5.25a1.5 1.5 0 011.5-1.5z' })
  ])
}

const KeyIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M15.75 5.25a3 3 0 013 3m3 0a6 6 0 01-7.029 5.912c-.563-.097-1.159.026-1.563.43L10.5 17.25H8.25v2.25H6v2.25H2.25v-2.818c0-.597.237-1.17.659-1.591l6.499-6.499c.404-.404.527-1 .43-1.563A6 6 0 1121.75 8.25z'
        })
      ]
    )
}

const BatchImageIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M6.827 6.175A2.31 2.31 0 015.186 7.23c-.38.054-.757.112-1.134.175C2.999 7.58 2.25 8.507 2.25 9.574V18a2.25 2.25 0 002.25 2.25h15A2.25 2.25 0 0021.75 18V9.574c0-1.067-.75-1.994-1.802-2.169a47.865 47.865 0 00-1.134-.175 2.31 2.31 0 01-1.64-1.055l-.822-1.316a2.25 2.25 0 00-1.906-1.059H9.554a2.25 2.25 0 00-1.906 1.059l-.821 1.316z'
        }),
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M16.5 12.75a4.5 4.5 0 11-9 0 4.5 4.5 0 019 0zM18.75 10.5h.008v.008h-.008V10.5z'
        })
      ]
    )
}

const ChartIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M3 13.125C3 12.504 3.504 12 4.125 12h2.25c.621 0 1.125.504 1.125 1.125v6.75C7.5 20.496 6.996 21 6.375 21h-2.25A1.125 1.125 0 013 19.875v-6.75zM9.75 8.625c0-.621.504-1.125 1.125-1.125h2.25c.621 0 1.125.504 1.125 1.125v11.25c0 .621-.504 1.125-1.125 1.125h-2.25a1.125 1.125 0 01-1.125-1.125V8.625zM16.5 4.125c0-.621.504-1.125 1.125-1.125h2.25C20.496 3 21 3.504 21 4.125v15.75c0 .621-.504 1.125-1.125 1.125h-2.25a1.125 1.125 0 01-1.125-1.125V4.125z'
        })
      ]
    )
}

const LeaderboardIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.7' },
      [
        h('rect', { x: '3.5', y: '10', width: '4.2', height: '10', rx: '1.3', 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }),
        h('rect', { x: '9.9', y: '4', width: '4.2', height: '16', rx: '1.3', 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }),
        h('rect', { x: '16.3', y: '7', width: '4.2', height: '13', rx: '1.3', 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }),
      ],
    ),
}

const GiftIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M21 11.25v8.25a1.5 1.5 0 01-1.5 1.5H5.25a1.5 1.5 0 01-1.5-1.5v-8.25M12 4.875A2.625 2.625 0 109.375 7.5H12m0-2.625V7.5m0-2.625A2.625 2.625 0 1114.625 7.5H12m0 0V21m-8.625-9.75h18c.621 0 1.125-.504 1.125-1.125v-1.5c0-.621-.504-1.125-1.125-1.125h-18c-.621 0-1.125.504-1.125 1.125v1.5c0 .621.504 1.125 1.125 1.125z'
        })
      ]
    )
}

const UserIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M15.75 6a3.75 3.75 0 11-7.5 0 3.75 3.75 0 017.5 0zM4.501 20.118a7.5 7.5 0 0114.998 0A17.933 17.933 0 0112 21.75c-2.676 0-5.216-.584-7.499-1.632z'
        })
      ]
    )
}

const UsersIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M15 19.128a9.38 9.38 0 002.625.372 9.337 9.337 0 004.121-.952 4.125 4.125 0 00-7.533-2.493M15 19.128v-.003c0-1.113-.285-2.16-.786-3.07M15 19.128v.106A12.318 12.318 0 018.624 21c-2.331 0-4.512-.645-6.374-1.766l-.001-.109a6.375 6.375 0 0111.964-3.07M12 6.375a3.375 3.375 0 11-6.75 0 3.375 3.375 0 016.75 0zm8.25 2.25a2.625 2.625 0 11-5.25 0 2.625 2.625 0 015.25 0z'
        })
      ]
    )
}

const FolderIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M2.25 12.75V12A2.25 2.25 0 014.5 9.75h15A2.25 2.25 0 0121.75 12v.75m-8.69-6.44l-2.12-2.12a1.5 1.5 0 00-1.061-.44H4.5A2.25 2.25 0 002.25 6v12a2.25 2.25 0 002.25 2.25h15A2.25 2.25 0 0021.75 18V9a2.25 2.25 0 00-2.25-2.25h-5.379a1.5 1.5 0 01-1.06-.44z'
        })
      ]
    )
}

const ChannelIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M6.429 9.75L2.25 12l4.179 2.25m0-4.5l5.571 3 5.571-3m-11.142 0L2.25 7.5 12 2.25l9.75 5.25-4.179 2.25m0 0l4.179 2.25L12 17.25 2.25 12m15.321-2.25l4.179 2.25L12 17.25l-9.75-5.25'
        })
      ]
    )
}

const ModelPlazaIcon = {
  render: () =>
    h(
      'svg',
      {
        fill: 'none',
        viewBox: '0 0 48 48',
        stroke: 'currentColor',
        'stroke-width': '4',
        'stroke-linecap': 'round',
        'stroke-linejoin': 'round',
      },
      [
        h('path', { d: 'M17 40L4 33V17L17 10L30 17V29' }),
        h('path', { d: 'M30 8L43 15V31L30 38L17 31V19' }),
      ],
    ),
}

const CreditCardIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M2.25 8.25h19.5M2.25 9h19.5m-16.5 5.25h6m-6 2.25h3m-3.75 3h15a2.25 2.25 0 002.25-2.25V6.75A2.25 2.25 0 0019.5 4.5h-15a2.25 2.25 0 00-2.25 2.25v10.5A2.25 2.25 0 004.5 19.5z'
        })
      ]
    )
}

const WalletIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M21 12a2.25 2.25 0 00-2.25-2.25H15a3 3 0 11-6 0H5.25A2.25 2.25 0 003 12m18 0v6a2.25 2.25 0 01-2.25 2.25H5.25A2.25 2.25 0 013 18v-6m18 0V9M3 12V9m18 0a2.25 2.25 0 00-2.25-2.25H5.25A2.25 2.25 0 003 9m18 0V6a2.25 2.25 0 00-2.25-2.25H5.25A2.25 2.25 0 003 6v3'
        })
      ]
    )
}

const RechargeSubscriptionIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'currentColor', viewBox: '0 0 1024 1024' },
      [
        h('path', {
          d: 'M512 992C247.3 992 32 776.7 32 512S247.3 32 512 32s480 215.3 480 480c0 84.4-22.2 167.4-64.2 240-8.9 15.3-28.4 20.6-43.7 11.7-15.3-8.8-20.5-28.4-11.7-43.7 36.4-62.9 55.6-134.8 55.6-208 0-229.4-186.6-416-416-416S96 282.6 96 512s186.6 416 416 416c17.7 0 32 14.3 32 32s-14.3 32-32 32z'
        }),
        h('path', {
          d: 'M640 512H384c-17.7 0-32-14.3-32-32s14.3-32 32-32h256c17.7 0 32 14.3 32 32s-14.3 32-32 32zM640 640H384c-17.7 0-32-14.3-32-32s14.3-32 32-32h256c17.7 0 32 14.3 32 32s-14.3 32-32 32z'
        }),
        h('path', {
          d: 'M512 480c-8.2 0-16.4-3.1-22.6-9.4l-128-128c-12.5-12.5-12.5-32.8 0-45.3s32.8-12.5 45.3 0l128 128c12.5 12.5 12.5 32.8 0 45.3-6.3 6.3-14.5 9.4-22.7 9.4z'
        }),
        h('path', {
          d: 'M512 480c-8.2 0-16.4-3.1-22.6-9.4-12.5-12.5-12.5-32.8 0-45.3l128-128c12.5-12.5 32.8-12.5 45.3 0s12.5 32.8 0 45.3l-128 128c-6.3 6.3-14.5 9.4-22.7 9.4z'
        }),
        h('path', {
          d: 'M512 736c-17.7 0-32-14.3-32-32V448c0-17.7 14.3-32 32-32s32 14.3 32 32v256c0 17.7-14.3 32-32 32zM896 992H512c-17.7 0-32-14.3-32-32s14.3-32 32-32h306.8l-73.4-73.4c-12.5-12.5-12.5-32.8 0-45.3s32.8-12.5 45.3 0l128 128c9.2 9.2 11.9 22.9 6.9 34.9S908.9 992 896 992z'
        })
      ]
    )
}

const GlobeIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M12 21a9.004 9.004 0 008.716-6.747M12 21a9.004 9.004 0 01-8.716-6.747M12 21c2.485 0 4.5-4.03 4.5-9S14.485 3 12 3m0 18c-2.485 0-4.5-4.03-4.5-9S9.515 3 12 3m0 0a8.997 8.997 0 017.843 4.582M12 3a8.997 8.997 0 00-7.843 4.582m15.686 0A11.953 11.953 0 0112 10.5c-2.998 0-5.74-1.1-7.843-2.918m15.686 0A8.959 8.959 0 0121 12c0 .778-.099 1.533-.284 2.253m0 0A17.919 17.919 0 0112 16.5c-3.162 0-6.133-.815-8.716-2.247m0 0A9.015 9.015 0 013 12c0-1.605.42-3.113 1.157-4.418'
        })
      ]
    )
}

const ServerIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M5.25 14.25h13.5m-13.5 0a3 3 0 01-3-3m3 3a3 3 0 100 6h13.5a3 3 0 100-6m-16.5-3a3 3 0 013-3h13.5a3 3 0 013 3m-19.5 0a4.5 4.5 0 01.9-2.7L5.737 5.1a3.375 3.375 0 012.7-1.35h7.126c1.062 0 2.062.5 2.7 1.35l2.587 3.45a4.5 4.5 0 01.9 2.7m0 0a3 3 0 01-3 3m0 3h.008v.008h-.008v-.008zm0-6h.008v.008h-.008v-.008zm-3 6h.008v.008h-.008v-.008zm0-6h.008v.008h-.008v-.008z'
        })
      ]
    )
}

const LibraryIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M3.75 6.75h11.25a1.5 1.5 0 011.5 1.5v8.25a1.5 1.5 0 01-1.5 1.5H3.75a1.5 1.5 0 01-1.5-1.5V8.25a1.5 1.5 0 011.5-1.5z'
        }),
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M19.5 8.25a1.5 1.5 0 011.5 1.5v7.5a3.75 3.75 0 01-3.75 3.75H8.25a1.5 1.5 0 01-1.5-1.5'
        }),
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M6 13.5l2.25-2.25 2.25 2.25 2.25-3 3 3.75'
        }),
        h('path', { 'stroke-linecap': 'round', 'stroke-linejoin': 'round', d: 'M7.5 9.75h.008v.008H7.5V9.75z' })
      ]
    )
}

const BellIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M14.857 17.082a23.848 23.848 0 005.454-1.31A8.967 8.967 0 0118 9.75V9a6 6 0 10-12 0v.75a8.967 8.967 0 01-2.312 6.022c1.733.64 3.56 1.085 5.455 1.31m5.714 0a24.255 24.255 0 01-5.714 0m5.714 0a3 3 0 11-5.714 0'
        })
      ]
    )
}

const TicketIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M16.5 6v.75m0 3v.75m0 3v.75m0 3V18m-9-5.25h5.25M7.5 15h3M3.375 5.25c-.621 0-1.125.504-1.125 1.125v3.026a2.999 2.999 0 010 5.198v3.026c0 .621.504 1.125 1.125 1.125h17.25c.621 0 1.125-.504 1.125-1.125v-3.026a2.999 2.999 0 010-5.198V6.375c0-.621-.504-1.125-1.125-1.125H3.375z'
        })
      ]
    )
}

const CogIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M9.594 3.94c.09-.542.56-.94 1.11-.94h2.593c.55 0 1.02.398 1.11.94l.213 1.281c.063.374.313.686.645.87.074.04.147.083.22.127.324.196.72.257 1.075.124l1.217-.456a1.125 1.125 0 011.37.49l1.296 2.247a1.125 1.125 0 01-.26 1.431l-1.003.827c-.293.24-.438.613-.431.992a6.759 6.759 0 010 .255c-.007.378.138.75.43.99l1.005.828c.424.35.534.954.26 1.43l-1.298 2.247a1.125 1.125 0 01-1.369.491l-1.217-.456c-.355-.133-.75-.072-1.076.124a6.57 6.57 0 01-.22.128c-.331.183-.581.495-.644.869l-.213 1.28c-.09.543-.56.941-1.11.941h-2.594c-.55 0-1.02-.398-1.11-.94l-.213-1.281c-.062-.374-.312-.686-.644-.87a6.52 6.52 0 01-.22-.127c-.325-.196-.72-.257-1.076-.124l-1.217.456a1.125 1.125 0 01-1.369-.49l-1.297-2.247a1.125 1.125 0 01.26-1.431l1.004-.827c.292-.24.437-.613.43-.992a6.932 6.932 0 010-.255c.007-.378-.138-.75-.43-.99l-1.004-.828a1.125 1.125 0 01-.26-1.43l1.297-2.247a1.125 1.125 0 011.37-.491l1.216.456c.356.133.751.072 1.076-.124.072-.044.146-.087.22-.128.332-.183.582-.495.644-.869l.214-1.281z'
        }),
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M15 12a3 3 0 11-6 0 3 3 0 016 0z'
        })
      ]
    )
}

const OrderIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M9 12h3.75M9 15h3.75M9 18h3.75m3 .75H18a2.25 2.25 0 002.25-2.25V6.108c0-1.135-.845-2.098-1.976-2.192a48.424 48.424 0 00-1.123-.08m-5.801 0c-.065.21-.1.433-.1.664 0 .414.336.75.75.75h4.5a.75.75 0 00.75-.75 2.25 2.25 0 00-.1-.664m-5.8 0A2.251 2.251 0 0113.5 2.25H15a2.25 2.25 0 012.15 1.586m-5.8 0c-.376.023-.75.05-1.124.08C9.095 4.01 8.25 4.973 8.25 6.108V8.25m0 0H4.875c-.621 0-1.125.504-1.125 1.125v11.25c0 .621.504 1.125 1.125 1.125h9.75c.621 0 1.125-.504 1.125-1.125V9.375c0-.621-.504-1.125-1.125-1.125H8.25zM6.75 12h.008v.008H6.75V12zm0 3h.008v.008H6.75V15zm0 3h.008v.008H6.75V18z'
        })
      ]
    )
}

const OrderListIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M19.5 14.25v-2.625a3.375 3.375 0 00-3.375-3.375h-1.5A1.125 1.125 0 0113.5 7.125v-1.5a3.375 3.375 0 00-3.375-3.375H8.25m0 12.75h7.5m-7.5 3H12M10.5 2.25H5.625c-.621 0-1.125.504-1.125 1.125v17.25c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 00-9-9z'
        })
      ]
    )
}

const SignalIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M9.348 14.651a3.75 3.75 0 010-5.303m5.304 0a3.75 3.75 0 010 5.303m-7.425 2.122a6.75 6.75 0 010-9.546m9.546 0a6.75 6.75 0 010 9.546M5.106 18.894c-3.808-3.807-3.808-9.98 0-13.788m13.788 0c3.808 3.807 3.808 9.98 0 13.788M12 12h.008v.008H12V12zm.375 0a.375.375 0 11-.75 0 .375.375 0 01.75 0z'
        })
      ]
    )
}

const ShieldIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M9 12.75L11.25 15 15 9.75m-3-7.036A11.959 11.959 0 013.598 6 11.99 11.99 0 003 9.749c0 5.592 3.824 10.29 9 11.623 5.176-1.332 9-6.03 9-11.622 0-1.31-.21-2.571-.598-3.751h-.152c-3.196 0-6.1-1.248-8.25-3.285z'
        })
      ]
    )
}

// Degradation check: a drawing canvas with a sparkle, for the SVG animation probes.
const DegradationIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('rect', { x: '3', y: '4.5', width: '13.5', height: '13.5', rx: '2.25', 'stroke-linecap': 'round', 'stroke-linejoin': 'round' }),
        h('path', { 'stroke-linecap': 'round', 'stroke-linejoin': 'round', d: 'M6 14.25l2.25-2.625 2.25 1.875 2.625-3.375' }),
        h('path', { 'stroke-linecap': 'round', 'stroke-linejoin': 'round', d: 'M19.5 3v3m-1.5-1.5h3M19.5 15.75v.008M20.25 11.25L18.75 12' })
      ]
    )
}

const PriceTagIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M9.568 3H5.25A2.25 2.25 0 003 5.25v4.318c0 .597.237 1.17.659 1.591l9.581 9.581c.699.699 1.78.872 2.607.33a18.095 18.095 0 005.223-5.223c.542-.827.369-1.908-.33-2.607L11.16 3.66A2.25 2.25 0 009.568 3z'
        }),
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'M6 6h.008v.008H6V6z'
        })
      ]
    )
}

const ChevronDownIcon = {
  render: () =>
    h(
      'svg',
      { fill: 'none', viewBox: '0 0 24 24', stroke: 'currentColor', 'stroke-width': '1.5' },
      [
        h('path', {
          'stroke-linecap': 'round',
          'stroke-linejoin': 'round',
          d: 'm19.5 8.25-7.5 7.5-7.5-7.5'
        })
      ]
    )
}

// Public-settings flags go through the registry in utils/featureFlags.ts,
// which handles the opt-in vs opt-out fallback when settings haven't loaded
// yet. Admin-only flags (not in public settings) stay inline below.
const flagChannelMonitor = makeSidebarFlag(FeatureFlags.channelMonitor)
const flagDegradationMonitor = makeSidebarFlag(FeatureFlags.degradationMonitor)
const flagImageWorkbench = makeSidebarFlag(FeatureFlags.imageWorkbench)
const flagVideoWorkbench = makeSidebarFlag(FeatureFlags.videoWorkbench)
const paymentAccess = usePaymentAccessStore()
// Hide stale links while a resumed tab or an authorization change is rechecked.
const flagPayment = () => paymentAccess.allowed && !paymentAccess.reconfirming
// The purchase page carries both the top-up tab and the subscription tab, so
// either offering keeps the entry visible. `undefined` (older backend / not yet
// refreshed) stays visible.
const flagPurchaseSubscription = () =>
  flagPayment() &&
  (paymentAccess.access?.subscription_plans_available !== false ||
    paymentAccess.access?.balance_recharge_available !== false)
const flagAvailableChannels = makeSidebarFlag(FeatureFlags.availableChannels)
const flagLeaderboard = makeSidebarFlag(FeatureFlags.leaderboard)
const flagRechargeEntry = makeSidebarFlag(FeatureFlags.rechargeEntry)
const flagModelPlaza = makeSidebarFlag(FeatureFlags.modelPlaza)
const flagAffiliate = makeSidebarFlag(FeatureFlags.affiliate)
const flagRiskControl = makeSidebarFlag(FeatureFlags.riskControl)
const flagOpsMonitoring = () => adminSettingsStore.opsMonitoringEnabled
const flagAdminPayment = () => adminSettingsStore.paymentEnabled
const flagBatchImageAccess = () => canUseBatchImage.value
// Admin-only: the resource library switch lives in admin settings, not public settings.
const flagResourceLibrary = () => adminSettingsStore.resourceLibraryEnabled

// buildSelfNavItems 构造用户自己的导航项（用户端主菜单和管理员的"我的账户"子菜单共享这组声明）。
// withDashboard=true 时包含仪表盘（用户端），false 时不含（管理员的个人区已经有独立仪表盘入口）。
//
// 条目顺序：密钥 → 批量生图 → 用量 → 可用渠道 → 渠道状态 → 降智检测 → 模型广场 → 订阅/支付 → 兑换/资料。
// 可用渠道紧挨渠道状态之上，让用户"先看自己能用什么、再看对应状态"。
function buildSelfNavItems(withDashboard: boolean): NavItem[] {
  const items: NavItem[] = []
  if (withDashboard) {
    items.push({ path: '/dashboard', label: t('nav.dashboard'), icon: DashboardIcon })
  }
  items.push(
    { path: '/keys', label: t('nav.apiKeys'), icon: KeyIcon },
    { path: '/image-workbench', label: t('imageWorkbench.navLabel'), icon: BatchImageIcon, featureFlag: flagImageWorkbench },
    { path: '/video-workbench', label: t('videoWorkbench.navLabel'), icon: { render: () => h(Icon, { name: 'play' }) }, featureFlag: flagVideoWorkbench },
    { path: '/batch-image', label: t('nav.batchImage'), icon: BatchImageIcon, hideInSimpleMode: true, featureFlag: flagBatchImageAccess },
    { path: '/usage', label: t('nav.usage'), icon: ChartIcon, hideInSimpleMode: true },
    { path: '/available-channels', label: t('nav.availableChannels'), icon: ChannelIcon, hideInSimpleMode: true, featureFlag: flagAvailableChannels },
    { path: '/monitor', label: t('nav.channelStatus'), icon: SignalIcon, featureFlag: flagChannelMonitor },
    { path: '/degradation', label: t('nav.degradationCheck'), icon: DegradationIcon, featureFlag: flagDegradationMonitor },
    { path: '/model-plaza', label: t('nav.modelPlaza'), icon: ModelPlazaIcon, featureFlag: flagModelPlaza },
    { path: '/subscriptions', label: t('nav.mySubscriptions'), icon: CreditCardIcon, hideInSimpleMode: true },
    { path: '/purchase', label: t('nav.buySubscription'), badge: paymentAccess.access?.exclusive_enabled === true ? t('nav.exclusivePayment') : undefined, icon: RechargeSubscriptionIcon, featureFlag: flagPurchaseSubscription },
    { path: '/orders', label: t('nav.myOrders'), icon: OrderListIcon, featureFlag: flagPayment },
    { path: '/redeem', label: t('nav.redeem'), icon: GiftIcon, hideInSimpleMode: true },
    { path: '/leaderboard', label: t('nav.leaderboard'), icon: LeaderboardIcon, hideInSimpleMode: true, featureFlag: flagLeaderboard },
    { path: '/recharge', label: t('nav.rechargeEntry'), icon: WalletIcon, hideInSimpleMode: true, featureFlag: flagRechargeEntry },
    { path: '/affiliate', label: t('nav.affiliate'), icon: UsersIcon, hideInSimpleMode: true, featureFlag: flagAffiliate },
    { path: '/profile', label: t('nav.profile'), icon: UserIcon },
  )
  return items
}

// finalizeNav 合并三重过滤：featureFlag 过滤 + simple 模式过滤。
function finalizeNav(items: NavItem[]): NavItem[] {
  const visible = applyFeatureFlags(items)
  return authStore.isSimpleMode ? visible.filter(item => !item.hideInSimpleMode) : visible
}

// User navigation items (for regular users)
const userNavItems = computed((): NavItem[] => finalizeNav(buildSelfNavItems(true)))

// Personal navigation items (for admin's "My Account" section, without Dashboard).
// Admins access 可用渠道 from this section just like regular users — there is no
// separate admin entry, since the page is purely a user-facing view.
const personalNavItems = computed((): NavItem[] => finalizeNav(buildSelfNavItems(false)))
const simplePaymentNavItems = computed(() => personalNavItems.value.filter(item => item.path === '/purchase' || item.path === '/orders'))

// Admin navigation items
const adminNavItems = computed((): NavItem[] => {
  const baseItems: NavItem[] = [
    { path: '/admin/dashboard', label: t('nav.dashboard'), icon: DashboardIcon },
    { path: '/admin/operations', label: t('nav.operations'), icon: OperationsIcon },
    { path: '/admin/ops', label: t('nav.ops'), icon: ChartIcon, featureFlag: flagOpsMonitoring },
    { path: '/admin/users', label: t('nav.users'), icon: UsersIcon, hideInSimpleMode: true },
    { path: '/admin/upstream', label: t('nav.upstream'), icon: UpstreamIcon, hideInSimpleMode: true },
    { path: '/admin/groups', label: t('nav.groups'), icon: FolderIcon, hideInSimpleMode: true },
    {
      path: '/admin/channels',
      label: t('nav.channelManagement'),
      icon: ChannelIcon,
      hideInSimpleMode: true,
      expandOnly: true,
      children: [
        { path: '/admin/channels/pricing', label: t('nav.channelPricing'), icon: PriceTagIcon },
        { path: '/admin/channels/monitor', label: t('nav.channelMonitor'), icon: SignalIcon, featureFlag: flagChannelMonitor },
        { path: '/admin/channels/degradation', label: t('nav.degradationMonitor'), icon: DegradationIcon, featureFlag: flagDegradationMonitor },
      ],
    },
    { path: '/admin/subscriptions', label: t('nav.subscriptions'), icon: CreditCardIcon, hideInSimpleMode: true },
    { path: '/admin/accounts', label: t('nav.accounts'), icon: GlobeIcon },
    { path: '/admin/resource-library', label: t('nav.resourceLibrary'), icon: LibraryIcon, hideInSimpleMode: true, featureFlag: flagResourceLibrary },
    { path: '/admin/announcements', label: t('nav.announcements'), icon: BellIcon },
    { path: '/admin/proxies', label: t('nav.proxies'), icon: ServerIcon },
    {
      path: '/admin/security-audit',
      label: t('nav.securityAudit'),
      icon: ShieldIcon,
      expandOnly: true,
      featureFlag: flagRiskControl,
      children: [
        { path: '/admin/risk-control', label: t('nav.contentModeration'), icon: ShieldIcon },
        { path: '/admin/prompt-audit', label: t('nav.promptAudit'), icon: ShieldIcon },
      ],
    },
    { path: '/admin/redeem', label: t('nav.redeemCodes'), icon: TicketIcon, hideInSimpleMode: true },
    { path: '/admin/promo-codes', label: t('nav.promoCodes'), icon: GiftIcon, hideInSimpleMode: true },
    {
      path: '/admin/affiliates',
      label: t('nav.affiliateManagement'),
      icon: UsersIcon,
      hideInSimpleMode: true,
      expandOnly: true,
      featureFlag: flagAffiliate,
      children: [
        { path: '/admin/affiliates/invites', label: t('nav.affiliateInviteRecords'), icon: UsersIcon },
        { path: '/admin/affiliates/rebates', label: t('nav.affiliateRebateRecords'), icon: OrderIcon },
        { path: '/admin/affiliates/transfers', label: t('nav.affiliateTransferRecords'), icon: CreditCardIcon },
      ],
    },
    {
      path: '/admin/orders',
      label: t('nav.orderManagement'),
      icon: OrderIcon,
      hideInSimpleMode: true,
      expandOnly: true,
      featureFlag: flagAdminPayment,
      children: [
        { path: '/admin/orders/dashboard', label: t('nav.paymentDashboard'), icon: ChartIcon },
        { path: '/admin/orders', label: t('nav.orderManagement'), icon: OrderIcon },
        { path: '/admin/orders/plans', label: t('nav.paymentPlans'), icon: CreditCardIcon },
      ],
    },
    { path: '/admin/usage', label: t('nav.usage'), icon: ChartIcon },
    { path: '/admin/audit-logs', label: t('nav.auditLogs'), icon: ShieldIcon, hideInSimpleMode: true },
  ]

  const visible = applyFeatureFlags(baseItems)

  // 简单模式下，在系统设置前插入 API密钥
  if (authStore.isSimpleMode) {
    const filtered = visible.filter(item => !item.hideInSimpleMode)
    filtered.push({ path: '/keys', label: t('nav.apiKeys'), icon: KeyIcon })
    filtered.push({ path: '/admin/settings', label: t('nav.settings'), icon: CogIcon })
    return filtered
  }

  visible.push({ path: '/admin/settings', label: t('nav.settings'), icon: CogIcon })
  return visible
})

const showPersonalSection = computed(() => isAdmin.value
  ? !authStore.isSimpleMode || simplePaymentNavItems.value.length > 0
  : !appStore.backendModeEnabled)

// Regular users get the full self menu with its dashboard; administrators get the
// personal menu (payment links only in simple mode) under their admin section.
const personalRows = computed((): NavItem[] => {
  if (!isAdmin.value) return userNavItems.value
  return authStore.isSimpleMode ? simplePaymentNavItems.value : personalNavItems.value
})

const adminSectionHasActive = computed(() => route.path.startsWith('/admin/'))

function toggleAdminPanel() {
  adminPanelExpanded.value = !adminPanelExpanded.value
  localStorage.setItem(adminPanelStorageKey, String(adminPanelExpanded.value))
}

function closeMobile() {
  appStore.setMobileOpen(false)
}

// Hover, keyboard focus or the first touch starts downloading the page, so the click often finds it ready.
function warmNavItem(item: NavItem) {
  if (item.openInNewWindow || item.expandOnly) return
  warmRoutePath(router, item.path)
}

const navPathsToWarm = computed(() => {
  const items: NavItem[] = isAdmin.value
    ? [...adminNavItems.value, ...(authStore.isSimpleMode ? simplePaymentNavItems.value : personalNavItems.value)]
    : userNavItems.value
  return items
    .flatMap((item) => [item, ...(item.children ?? [])])
    .filter((item) => !item.openInNewWindow && !item.expandOnly)
    .map((item) => item.path)
})

let cancelIdleWarm: (() => void) | null = null

// On phones the drawer closes shortly after a tap, so the press feedback is seen first.
function handleMenuItemClick() {
  if (mobileOpen.value) {
    setTimeout(() => {
      appStore.setMobileOpen(false)
    }, 150)
  }
}

// Only the attributes each element needs. Passing `href: undefined` to a RouterLink
// would replace the href it renders, leaving a link that Tab and middle-click skip.
function navLinkAttrs(item: NavItem): Record<string, string> {
  return item.openInNewWindow
    ? { href: router.resolve(item.path).href, target: '_blank', rel: 'noopener noreferrer' }
    : { to: item.path }
}

function isActive(path: string): boolean {
  return route.path === path || route.path.startsWith(path + '/')
}

function isGroupActive(item: NavItem): boolean {
  if (!item.children) return false
  return item.children.some(child => route.path === child.path)
}

function isGroupExpanded(item: NavItem): boolean {
  return expandedGroups.value.has(item.path) || isGroupActive(item)
}

function groupId(item: NavItem): string {
  return `sidebar-group${item.path.replace(/[^a-z0-9]+/gi, '-')}`
}

function toggleGroup(item: NavItem) {
  if (expandedGroups.value.has(item.path)) {
    expandedGroups.value.delete(item.path)
  } else {
    expandedGroups.value.add(item.path)
  }
}

/**
 * Click handler for expandable parent items.
 * - When `expandOnly` is true: only toggle the expand state.
 * - Otherwise: navigate to the parent path (router-link semantics) and make sure
 *   the group is expanded.
 */
function handleGroupClick(item: NavItem) {
  if (item.expandOnly) {
    toggleGroup(item)
    return
  }
  if (route.path !== item.path) {
    router.push(item.path)
  }
  if (!expandedGroups.value.has(item.path)) {
    expandedGroups.value.add(item.path)
  }
}

// ==================== Sliding ink indicator ====================
//
// The active row paints its own ink, so it is right before any script runs and
// moves with its row when a panel or group opens, the window resizes or the list
// scrolls. When the active row changes, one absolutely positioned block takes over:
// it starts on the previous row, slides to the new one (transform and height) and
// hands back to the row's ink when it lands. If the new page has no visible row,
// the block fades out where the old row was.

const INK_SLIDE_MS = 280
// Positions older than this are stale (the page was reached some other way).
const INK_HANDOFF_WINDOW_MS = 4000
// With reduced motion the block starts at most this far from its target.
const REDUCED_MOTION_MAX_TRAVEL_PX = 48

let inkRect: RowRect | null = null
let inkFinishTimer: ReturnType<typeof setTimeout> | null = null
let layoutSettleTimer: ReturnType<typeof setTimeout> | null = null
let resizeFrame = 0
let resizeObserver: ResizeObserver | null = null

const prefersReducedMotion = () =>
  typeof window.matchMedia === 'function' && window.matchMedia('(prefers-reduced-motion: reduce)').matches

function activeRowElement(): HTMLElement | null {
  return navTrackRef.value?.querySelector<HTMLElement>('.sidebar-link-active') ?? null
}

function rowForPath(path: string): HTMLElement | null {
  const rows = navTrackRef.value?.querySelectorAll<HTMLElement>('[data-nav-path]') ?? []
  return Array.from(rows).find((row) => row.dataset.navPath === path) ?? null
}

function measureRow(row: HTMLElement): RowRect | null {
  const track = navTrackRef.value
  if (!track) return null
  // A row inside a closed panel or group has no visible ink to follow.
  if (row.closest('.sidebar-collapsible:not(.is-open)')) return null
  const rowBox = row.getBoundingClientRect()
  if (rowBox.height === 0) return null
  const trackBox = track.getBoundingClientRect()
  return { x: rowBox.left - trackBox.left, y: rowBox.top - trackBox.top, width: rowBox.width, height: rowBox.height }
}

function measureActiveRow(): RowRect | null {
  const row = activeRowElement()
  return row ? measureRow(row) : null
}

function placeInk(rect: RowRect) {
  const ink = indicatorRef.value
  if (!ink) return
  ink.style.width = `${rect.width}px`
  ink.style.height = `${rect.height}px`
  ink.style.transform = `translate3d(${rect.x}px, ${rect.y}px, 0)`
}

// Rows stop painting their own ink. Call before the DOM or styles change, so the
// row that loses the active state drops its ink at once instead of fading it out.
function beginSlide() {
  navTrackRef.value?.classList.add('is-sliding')
}

// Back to rest: the active row shows its own ink and the block is hidden.
function settleInk() {
  if (inkFinishTimer) {
    clearTimeout(inkFinishTimer)
    inkFinishTimer = null
  }
  navTrackRef.value?.classList.remove('is-sliding', 'is-arriving')
  indicatorRef.value?.classList.remove('is-visible', 'is-moving', 'is-fading')
}

function onIndicatorTransitionEnd(event: TransitionEvent) {
  const ink = indicatorRef.value
  if (!ink || event.target !== ink) return
  // A slide ends with its transform; a fade-out ends with its opacity.
  if (event.propertyName === 'transform' || (event.propertyName === 'opacity' && ink.classList.contains('is-fading'))) {
    settleInk()
  }
}

function finishInkLater(ms: number) {
  if (inkFinishTimer) clearTimeout(inkFinishTimer)
  // transitionend does not arrive when the tab is hidden mid-slide.
  inkFinishTimer = setTimeout(settleInk, ms + 80)
}

/**
 * Move the ink block from one row to another (or fade it out when `to` is null).
 * `leavingRow` is a freshly mounted copy of the previous active row at the same
 * place: it starts in the active colours and fades back as the ink leaves it.
 */
function slideInk(from: RowRect | null, to: RowRect | null, leavingRow: HTMLElement | null = null) {
  const ink = indicatorRef.value
  const track = navTrackRef.value
  inkRect = to
  if (!ink || !track || !from || (to && Math.abs(from.y - to.y) < 1 && Math.abs(from.height - to.height) < 1)) {
    settleInk()
    return
  }

  // Reduced motion keeps the motion but shortens the trip: the old row's ink
  // fades where it is while the block fades in one short step from its target.
  const reduced = Boolean(to) && prefersReducedMotion()
  let start = from
  if (to && reduced) {
    const offset = Math.max(-REDUCED_MOTION_MAX_TRAVEL_PX, Math.min(REDUCED_MOTION_MAX_TRAVEL_PX, from.y - to.y))
    start = { ...to, y: to.y + offset }
  }

  // Park the block with no transition, then let it go.
  track.classList.add('is-sliding')
  track.classList.remove('is-arriving')
  ink.classList.remove('is-moving', 'is-fading', 'is-visible')
  leavingRow?.classList.add('sidebar-link-leaving')
  placeInk(start)
  if (!reduced) ink.classList.add('is-visible')
  void ink.offsetWidth
  leavingRow?.classList.remove('sidebar-link-leaving')
  if (to) {
    // The new row's text brightens while the block travels to it.
    track.classList.add('is-arriving')
    ink.classList.add('is-moving', 'is-visible')
    placeInk(to)
    finishInkLater(INK_SLIDE_MS)
  } else {
    ink.classList.add('is-fading')
    ink.classList.remove('is-visible')
    finishInkLater(200)
  }
}

// Keep the recorded position current without animating.
function syncInkRect() {
  inkRect = measureActiveRow()
}

function updateScrollFade() {
  const nav = sidebarNavRef.value
  if (!nav) return
  scrollFade.top = nav.scrollTop > 2
  scrollFade.bottom = nav.scrollTop + nav.clientHeight < nav.scrollHeight - 2
}

// Navigation that keeps this sidebar mounted. The watcher runs before the DOM
// updates, so the old row is measured where it is now.
watch(() => route.path, () => {
  const from = measureActiveRow() ?? inkRect
  if (from) beginSlide()
  void nextTick(() => slideInk(from, measureActiveRow()))
})

// Opening or closing a panel or group moves rows; the row's own ink follows them,
// so only the recorded position and the scroll fades need refreshing afterwards.
watch([adminPanelExpanded, () => [...expandedGroups.value].join('|')], () => {
  settleInk()
  if (layoutSettleTimer) clearTimeout(layoutSettleTimer)
  layoutSettleTimer = setTimeout(() => {
    syncInkRect()
    updateScrollFade()
  }, 260)
})

// Fetch admin settings (for feature-gated nav items like Ops).
watch(
  isAdmin,
  (v) => {
    if (v) {
      adminSettingsStore.fetch()
    }
  },
  { immediate: true }
)

onMounted(() => {
  // Once the current page has settled, quietly fetch the other menu pages.
  cancelIdleWarm = warmRoutePathsWhenIdle(router, navPathsToWarm.value)
  void refreshBatchImageAccess()
  if (isAdmin.value) {
    adminSettingsStore.fetch()
  }
  // Continue the slide from the row the previous page's sidebar had active.
  const previous = lastActiveRow && Date.now() - lastActiveRow.at < INK_HANDOFF_WINDOW_MS ? lastActiveRow : null
  lastActiveRow = null
  // Before anything reads layout, so the new row never paints its ink early.
  if (previous) beginSlide()
  // Restore sidebar scroll position after route change re-mounts the component
  void nextTick(() => {
    if (sidebarNavRef.value && appStore.sidebarScrollTop > 0) {
      sidebarNavRef.value.scrollTop = appStore.sidebarScrollTop
    }
    updateScrollFade()
    if (!previous) {
      syncInkRect()
      return
    }
    // Start where the ink was last seen. If the old row sits at that same spot in
    // this list, it also fades from the active colours back to its own.
    const previousRow = rowForPath(previous.path)
    const previousRect = previousRow ? measureRow(previousRow) : null
    const samePlace = previousRect !== null && Math.abs(previousRect.y - previous.rect.y) < 1
    slideInk(previous.rect, measureActiveRow(), samePlace ? previousRow : null)
  })
  if (typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(() => {
      cancelAnimationFrame(resizeFrame)
      resizeFrame = requestAnimationFrame(() => {
        syncInkRect()
        updateScrollFade()
      })
    })
    if (sidebarNavRef.value) resizeObserver.observe(sidebarNavRef.value)
    if (navTrackRef.value) resizeObserver.observe(navTrackRef.value)
  }
})

onBeforeUnmount(() => {
  cancelIdleWarm?.()
  cancelAnimationFrame(resizeFrame)
  if (inkFinishTimer) clearTimeout(inkFinishTimer)
  if (layoutSettleTimer) clearTimeout(layoutSettleTimer)
  resizeObserver?.disconnect()
  if (sidebarNavRef.value) {
    appStore.sidebarScrollTop = sidebarNavRef.value.scrollTop
  }
  // The route has already changed, but this DOM still shows the row that was
  // active before, which is where the next sidebar's ink starts.
  const row = activeRowElement()
  const rect = row ? measureRow(row) : null
  const path = row?.dataset.navPath
  lastActiveRow = rect && path ? { path, rect, at: Date.now() } : null
})
</script>

<style scoped>
/* ==================== Frame ====================
 * One floating paper panel, inset .75rem from the viewport. 15.25rem wide so it
 * ends exactly where the content column (lg:ml-64) begins and the header's own
 * .75rem margin is the gap between them. */
.sidebar {
  --sidebar-ink: #3f3420;
  --sidebar-paper: var(--md-sys-color-surface);
  --sidebar-label: #5b5238;
  --sidebar-icon: #8a7442;
  --sidebar-muted: #6b6045;
  --sidebar-gold: #e9b824;
  --sidebar-gold-ink: #7e5600;
  --sidebar-ease: cubic-bezier(0.22, 1, 0.36, 1);

  position: fixed;
  z-index: 50;
  top: max(0.75rem, env(safe-area-inset-top, 0px));
  bottom: max(0.75rem, env(safe-area-inset-bottom, 0px));
  left: max(0.75rem, env(safe-area-inset-left, 0px));
  width: 15.25rem;
  max-width: calc(100vw - 1.5rem);
  /* Phones: parked off-screen and hidden, so its links cannot take focus. */
  transform: translate3d(calc(-100% - 1.5rem), 0, 0);
  visibility: hidden;
  transition:
    transform 280ms var(--sidebar-ease),
    visibility 0s linear 280ms;
}

.sidebar.sidebar-open {
  transform: none;
  visibility: visible;
  transition:
    transform 280ms var(--sidebar-ease),
    visibility 0s;
}

.sidebar-panel {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
  height: 100%;
  padding: 0.75rem;
  border-radius: 1.5rem;
  background: var(--sidebar-paper);
  /* Over the scrim the drawer floats higher than the docked desktop panel. */
  box-shadow: var(--theme-elevation-3);
}

@media (min-width: 1024px) {
  .sidebar,
  .sidebar.sidebar-open {
    transform: none;
    visibility: visible;
    transition: none;
  }

  .sidebar-panel {
    box-shadow: var(--theme-elevation-1);
  }
}

/* ==================== Brand ==================== */
.sidebar-brand {
  position: relative;
  /* The version popover opens over the list below. */
  z-index: 2;
  display: flex;
  flex: none;
  align-items: center;
  gap: 0.75rem;
  padding: 0.75rem;
  border-radius: 1.125rem;
  background: var(--theme-fill);
}

.sidebar-logo {
  display: flex;
  flex: none;
  align-items: center;
  justify-content: center;
  width: 2.75rem;
  height: 2.75rem;
  padding: 0.3125rem;
  border-radius: 0.875rem;
  background: var(--sidebar-paper);
  box-shadow: 0 1px 2px rgb(86 52 6 / 0.06), 0 6px 14px -8px rgb(86 52 6 / 0.3);
  transition: transform 200ms var(--sidebar-ease);
}

.sidebar-logo:hover {
  transform: translateY(-1px);
}

.sidebar-logo-image {
  width: 100%;
  height: 100%;
  border-radius: 0.5rem;
  object-fit: contain;
}

.sidebar-brand-text {
  display: flex;
  flex: 1 1 auto;
  flex-direction: column;
  align-items: flex-start;
  gap: 0.25rem;
  min-width: 0;
}

.sidebar-brand-title {
  display: block;
  max-width: 100%;
  overflow: hidden;
  border-radius: 0.375rem;
  color: var(--sidebar-ink);
  font-size: 1rem;
  font-weight: 700;
  line-height: 1.375rem;
  text-overflow: ellipsis;
  white-space: nowrap;
  transition: color 160ms ease;
}

.sidebar-brand-title:hover {
  color: var(--sidebar-gold-ink);
}

/* Up-to-date and static version pills sit on paper inside the tinted block. The
 * amber update-available state keeps its own colours. */
.sidebar-brand :deep(.version-pill.bg-gray-100),
.sidebar-brand :deep(span.version-pill) {
  background: var(--sidebar-paper);
  color: var(--sidebar-gold-ink);
}

.sidebar-brand :deep(span.version-pill) {
  padding: 0.25rem 0.625rem;
  font-weight: 500;
}

.sidebar-brand :deep(.version-pill.bg-gray-100:hover) {
  background: var(--theme-fill-hover);
}

.sidebar-brand :deep(.version-popover) {
  box-shadow: var(--theme-elevation-3);
}

/* ==================== Scrolling list ==================== */
@property --sidebar-fade-top {
  syntax: '<length>';
  inherits: false;
  initial-value: 0px;
}

@property --sidebar-fade-bottom {
  syntax: '<length>';
  inherits: false;
  initial-value: 0px;
}

/* Hidden rows above or below fade into the paper instead of ending at a line. */
.sidebar-nav {
  --sidebar-fade-top: 0px;
  --sidebar-fade-bottom: 0px;
  flex: 1 1 auto;
  min-height: 0;
  overflow-x: hidden;
  overflow-y: auto;
  overscroll-behavior: contain;
  -webkit-mask-image: linear-gradient(to bottom, transparent 0, #000 var(--sidebar-fade-top), #000 calc(100% - var(--sidebar-fade-bottom)), transparent 100%);
  mask-image: linear-gradient(to bottom, transparent 0, #000 var(--sidebar-fade-top), #000 calc(100% - var(--sidebar-fade-bottom)), transparent 100%);
  transition:
    --sidebar-fade-top 200ms ease,
    --sidebar-fade-bottom 200ms ease;
}

.sidebar-nav.has-fade-top {
  --sidebar-fade-top: 1.5rem;
}

.sidebar-nav.has-fade-bottom {
  --sidebar-fade-bottom: 1.75rem;
}

.sidebar-track {
  position: relative;
  display: flex;
  flex-direction: column;
  gap: 1.125rem;
  padding-bottom: 0.25rem;
}

.sidebar-section {
  display: flex;
  flex-direction: column;
}

/* Section headings: small muted labels, no cards or lines. Like rows they sit
 * above the sliding ink block. */
.sidebar-section-label,
.sidebar-section-toggle {
  position: relative;
  z-index: 1;
  display: flex;
  align-items: center;
  gap: 0.5rem;
  min-height: 1.875rem;
  padding: 0 0.75rem;
  border-radius: 0.75rem;
  color: var(--sidebar-muted);
  font-size: 0.75rem;
  font-weight: 600;
  letter-spacing: 0.04em;
  line-height: 1rem;
}

.sidebar-section-toggle {
  width: 100%;
  background-color: transparent;
  text-align: left;
  transition:
    background-color 160ms ease,
    color 160ms ease;
}

.sidebar-section-toggle:hover {
  background-color: var(--theme-fill);
  color: var(--sidebar-ink);
}

.sidebar-section-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* While the admin rows are folded away, a gold dot says the open page is in there. */
.sidebar-section-marker {
  width: 0.375rem;
  height: 0.375rem;
  border-radius: 9999px;
  background: #a87a00;
  opacity: 0;
  transform: scale(0.4);
  transition:
    opacity 200ms ease,
    transform 240ms var(--sidebar-ease);
}

.sidebar-section-toggle.has-active .sidebar-section-marker {
  opacity: 1;
  transform: none;
}

.sidebar-rows {
  display: flex;
  flex-direction: column;
  gap: 0.125rem;
}

.sidebar-section-label + .sidebar-rows,
.admin-panel-section .sidebar-rows {
  padding-top: 0.25rem;
}

/* ==================== Rows ==================== */
.sidebar-link {
  position: relative;
  /* Above the sliding ink block. */
  z-index: 1;
  display: flex;
  align-items: center;
  gap: 0.75rem;
  width: 100%;
  height: 2.5rem;
  padding: 0 0.75rem;
  border-radius: 0.875rem;
  background-color: transparent;
  color: var(--sidebar-label);
  font-size: 0.875rem;
  font-weight: 500;
  line-height: 1.25rem;
  text-align: left;
  transition:
    background-color 160ms ease,
    color 160ms ease;
}

.sidebar-link-icon {
  flex: none;
  width: 1.125rem;
  height: 1.125rem;
  color: var(--sidebar-icon);
  transition: color 160ms ease;
}

.sidebar-link-label {
  flex: 1 1 auto;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.sidebar-link:hover {
  background-color: var(--theme-fill);
  color: var(--sidebar-ink);
}

.sidebar-link:hover .sidebar-link-icon {
  color: var(--sidebar-gold-ink);
}

.sidebar-link:active {
  background-color: var(--theme-fill-hover);
}

/* A group whose child is open names itself in ink. */
.sidebar-link.is-current {
  color: var(--sidebar-ink);
  font-weight: 600;
}

.sidebar-link.is-current .sidebar-link-icon {
  color: var(--sidebar-gold-ink);
}

/* The active row is ink. Only its text colour animates, so when the sliding
 * block lands and hands over, the row's own background takes its place in the
 * same frame. */
.sidebar-link-active,
.sidebar-link-active:hover,
.sidebar-link-active:active {
  background-color: var(--sidebar-ink);
  color: var(--sidebar-paper);
  font-weight: 600;
  transition: color 160ms ease;
}

.sidebar-link-active .sidebar-link-icon,
.sidebar-link-active:hover .sidebar-link-icon {
  color: var(--sidebar-gold);
}

/* While the block travels, rows paint no ink of their own and backgrounds do not
 * fade, so the moving block is the only ink on screen. The destination row's
 * text turns light as the block arrives; the row it left (marked "leaving" for
 * one frame on a fresh mount) fades back to its resting colours. */
.sidebar-track.is-sliding .sidebar-link {
  transition: color 160ms ease;
}

.sidebar-track.is-sliding .sidebar-link-active {
  background-color: transparent;
  color: var(--sidebar-label);
}

.sidebar-track.is-sliding .sidebar-link-active .sidebar-link-icon {
  color: var(--sidebar-icon);
}

.sidebar-track.is-sliding.is-arriving .sidebar-link-active {
  color: var(--sidebar-paper);
  transition: color 240ms ease 40ms;
}

.sidebar-track.is-sliding.is-arriving .sidebar-link-active .sidebar-link-icon {
  color: var(--sidebar-gold);
  transition: color 240ms ease 40ms;
}

.sidebar-track.is-sliding .sidebar-link.sidebar-link-leaving,
.sidebar-track.is-sliding .sidebar-link.sidebar-link-leaving .sidebar-link-icon {
  transition: none;
}

.sidebar-track.is-sliding .sidebar-link.sidebar-link-leaving {
  background-color: var(--sidebar-ink);
  color: var(--sidebar-paper);
}

.sidebar-track.is-sliding .sidebar-link.sidebar-link-leaving .sidebar-link-icon {
  color: var(--sidebar-gold);
}

.sidebar-link:focus-visible,
.sidebar-section-toggle:focus-visible {
  outline: 2px solid var(--control-focus);
  outline-offset: -2px;
}

.sidebar-link-active:focus-visible {
  outline-color: var(--sidebar-gold);
}

.sidebar-brand-title:focus-visible {
  outline-offset: 2px;
}

.sidebar-exclusive-badge {
  flex: none;
  margin-left: auto;
  padding: 0 0.4375rem;
  border-radius: 9999px;
  background: color-mix(in srgb, var(--sidebar-gold) 22%, var(--sidebar-paper));
  color: #6e4c00;
  font-size: 0.625rem;
  font-weight: 600;
  line-height: 1.125rem;
}

.sidebar-track:is(:not(.is-sliding), .is-arriving) .sidebar-link-active .sidebar-exclusive-badge {
  background: color-mix(in srgb, var(--sidebar-gold) 24%, var(--sidebar-ink));
  color: #ffe7a3;
}

/* ==================== Sliding ink ==================== */
.sidebar-indicator {
  position: absolute;
  z-index: 0;
  top: 0;
  left: 0;
  width: 0;
  height: 0;
  border-radius: 0.875rem;
  background: var(--sidebar-ink);
  opacity: 0;
  pointer-events: none;
}

.sidebar-indicator.is-visible {
  opacity: 1;
}

.sidebar-indicator.is-moving {
  transition:
    transform 280ms var(--sidebar-ease),
    width 280ms var(--sidebar-ease),
    height 280ms var(--sidebar-ease);
}

/* The active page is not in the list (or is folded away): the ink fades out where it was. */
.sidebar-indicator.is-fading {
  opacity: 0;
  transition: opacity 200ms ease;
}

/* ==================== Expanding groups ==================== */
.sidebar-group {
  display: flex;
  flex-direction: column;
}

.sidebar-chevron {
  flex: none;
  width: 1rem;
  height: 1rem;
  margin-left: auto;
  color: var(--sidebar-icon);
  transition: transform 240ms var(--sidebar-ease);
}

.sidebar-chevron.is-open {
  transform: rotate(180deg);
}

.sidebar-collapsible {
  display: grid;
  grid-template-rows: 0fr;
  opacity: 0;
  visibility: hidden;
  transition:
    grid-template-rows 240ms var(--sidebar-ease),
    opacity 160ms ease,
    visibility 0s linear 240ms;
}

.sidebar-collapsible.is-open {
  grid-template-rows: 1fr;
  opacity: 1;
  visibility: visible;
  transition:
    grid-template-rows 240ms var(--sidebar-ease),
    opacity 200ms ease 40ms,
    visibility 0s;
}

.sidebar-collapsible-inner {
  min-height: 0;
  overflow: hidden;
}

.sidebar-children {
  display: flex;
  flex-direction: column;
  gap: 0.125rem;
  padding: 0.125rem 0 0.25rem 1.25rem;
}

.sidebar-link-child {
  gap: 0.625rem;
  height: 2.25rem;
  font-size: 0.8125rem;
}

.sidebar-link-child .sidebar-link-icon {
  width: 1rem;
  height: 1rem;
}

/* ==================== Phone scrim ==================== */
.mobile-sidebar-backdrop {
  background: var(--theme-scrim);
  -webkit-backdrop-filter: blur(2px);
  backdrop-filter: blur(2px);
}

.sidebar-scrim-enter-active,
.sidebar-scrim-leave-active {
  transition: opacity 240ms ease;
}

.sidebar-scrim-enter-from,
.sidebar-scrim-leave-to {
  opacity: 0;
}

/* ==================== Reduced motion ====================
 * The owner keeps this setting on and still wants feedback, so fades stay and
 * travel gets shorter: the drawer drifts 1rem instead of crossing the screen,
 * the ink starts at most a row away (see slideInkTo) and folds run faster. */
@media (prefers-reduced-motion: reduce) {
  .sidebar-indicator.is-moving {
    transition:
      transform 200ms ease-out,
      width 200ms ease-out,
      height 200ms ease-out,
      opacity 160ms ease;
  }

  /* The row that loses the ink fades it out instead of dropping it. */
  .sidebar-track.is-sliding .sidebar-link {
    transition:
      background-color 160ms ease,
      color 160ms ease;
  }

  .sidebar-collapsible,
  .sidebar-collapsible.is-open {
    transition-duration: 160ms, 160ms, 0s;
  }

  .sidebar-collapsible:not(.is-open) {
    transition-delay: 0s, 0s, 160ms;
  }

  .sidebar-chevron,
  .sidebar-section-marker {
    transition-duration: 160ms;
  }

  .sidebar-logo:hover {
    transform: none;
  }
}

@media (prefers-reduced-motion: reduce) and (max-width: 1023.98px) {
  .sidebar {
    opacity: 0;
    transform: translate3d(-1rem, 0, 0);
    transition:
      opacity 200ms ease,
      transform 200ms ease-out,
      visibility 0s linear 200ms;
  }

  .sidebar.sidebar-open {
    opacity: 1;
    transform: none;
    transition:
      opacity 200ms ease,
      transform 200ms ease-out,
      visibility 0s;
  }
}
</style>
