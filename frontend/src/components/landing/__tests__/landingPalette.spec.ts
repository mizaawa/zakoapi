import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'
import { describe, expect, it } from 'vitest'

const here = dirname(fileURLToPath(import.meta.url))
const scoped = (path: string) => {
  const source = readFileSync(resolve(here, path), 'utf8')
  return source.slice(source.indexOf('<style scoped>'))
}
const home = scoped('../../../views/HomeView.vue')
const marquee = scoped('../AgentMarquee.vue')
const header = scoped('../PublicHeader.vue')
const quickStart = scoped('../QuickStart.vue')
const pricePreview = scoped('../PricePreview.vue')
const landing = { home, marquee, header, quickStart, pricePreview }

// Body of the first top-level rule whose selector is exactly `selector`.
const rule = (css: string, selector: string) => {
  const escaped = selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  return css.match(new RegExp(`(?:^|\\n|\\} )${escaped} \\{([^}]+)\\}`))?.[1] ?? ''
}
const PILL_SHADOW = 'box-shadow: 0 1px 2px rgb(86 52 6 / .05), 0 6px 16px -10px rgb(86 52 6 / .3)'

describe('landing palette', () => {
  it('puts both client rows on one borderless paper pill of the same size', () => {
    const pill = rule(marquee, '.lane-track li')
    expect(pill).toContain('background: var(--md-sys-color-surface)')
    expect(pill).toContain(PILL_SHADOW)
    expect(pill).toContain('border-radius: 999px')
    expect(pill).toContain('font-weight: 600')
    expect(pill).toContain('color: var(--md-sys-color-on-surface)')
    expect(marquee).not.toMatch(/border:\s*1px/)

    // One size for both rows: no per-tier padding, font or icon overrides.
    expect(marquee).toContain('padding: .48rem 1rem')
    expect(marquee).toContain('width: 1.15rem')
    expect(marquee).not.toMatch(/\.is-(primary|secondary) (\.lane-track li|svg)\s*\{/)
  })

  it('keeps the AI platform strip as bare marks without a pill', () => {
    const item = rule(home, '.track li')
    expect(item).not.toContain('background')
    expect(item).not.toContain('box-shadow')
    expect(item).not.toContain('border-radius')
    expect(item).toContain('font-size: 1.22rem')
  })

  it('keeps all three marquees scrolling whatever the motion preference', () => {
    expect(rule(marquee, '.lane-track')).toContain('animation: lane-slide var(--duration) linear infinite')
    expect(rule(home, '.track')).toContain('animation: slide 36s linear infinite reverse')
    expect(marquee).not.toContain('prefers-reduced-motion')
    expect(home).not.toContain('prefers-reduced-motion: no-preference')
    const reduced = home.slice(home.indexOf('@media (prefers-reduced-motion: reduce)'))
    expect(reduced.slice(0, reduced.indexOf('\n}'))).not.toMatch(/\.track|animation:\s*none/)
  })

  it('keeps the title animation under reduced motion with shorter travel', () => {
    expect(rule(home, '.title-char')).toContain('animation: type-in ')
    expect(rule(home, '.title-ink')).toContain('rgb(241 226 174 / .55)')
    expect(home).not.toMatch(/#ffe58a|#ffd35a/)
    const reduced = home.slice(home.indexOf('@media (prefers-reduced-motion: reduce)'))
    expect(reduced).toContain('.title-char { animation-name: type-in-soft; }')
  })

  it('uses an ink primary and a fill secondary for the hero actions', () => {
    expect(rule(home, '.primary')).toContain('background: var(--md-sys-color-on-surface)')
    expect(rule(home, '.primary')).toContain('color: var(--md-sys-color-surface)')
    expect(rule(home, '.primary:hover')).toContain('background: var(--theme-ink-hover)')
    expect(rule(home, '.secondary')).toContain('background: var(--theme-fill)')
    expect(rule(home, '.secondary:hover')).toContain('background: var(--theme-fill-hover)')
    expect(rule(home, '.compact-primary-button')).toContain('background: var(--md-sys-color-on-surface)')
    expect(rule(header, '.account')).toContain('background: var(--md-sys-color-on-surface)')
    expect(rule(header, '.account:hover')).toContain('background: var(--theme-ink-hover)')
  })

  it('sets the comparison on a paper panel with a filled, gold-ink "us" column', () => {
    expect(rule(home, '.comparison')).toContain('box-shadow: var(--theme-elevation-1)')
    expect(rule(home, '.comparison-table thead th')).toContain('background: #fbf6e6')
    const us = rule(home, '.comparison-table .comparison-us')
    expect(us).toContain('background: var(--theme-fill)')
    expect(us).toContain('color: #7e5600')
    expect(home).not.toContain('#ffefac')
  })

  it('replaces the header hairline with a shadow that appears on scroll', () => {
    expect(rule(header, '.public-header')).not.toContain('border-bottom')
    expect(rule(header, '.public-header.is-scrolled')).toContain('box-shadow')
  })

  // Row dividers inside tables are allowed, as in the console tables; outlines
  // around panels and controls and rules between sections are not.
  it('draws no hairline borders around landing panels, controls or sections', () => {
    for (const [name, css] of Object.entries(landing)) {
      expect(css, name).not.toMatch(/(?:^|[\s;{])border(?:-top)?:\s*1px/)
    }
  })
})
