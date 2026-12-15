import { readFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

import { describe, expect, it } from 'vitest'

const dir = dirname(fileURLToPath(import.meta.url))
const styleSource = readFileSync(resolve(dir, '../style.css'), 'utf8')
const keyCard = readFileSync(resolve(dir, '../components/keys/KeyCard.vue'), 'utf8')
const toastSource = readFileSync(resolve(dir, '../components/common/Toast.vue'), 'utf8')

function getBlock(selector: string, source = styleSource): string {
  const escapedSelector = selector.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
  const match = source.match(new RegExp(`${escapedSelector}\\s*{([^}]+)}`))
  if (!match) throw new Error(`Missing CSS block: ${selector}`)
  return match[1]
}

function getVariable(block: string, name: string): string {
  const match = block.match(new RegExp(`${name}:\\s*(#[0-9a-f]{6})`, 'i'))
  if (!match) throw new Error(`Missing CSS variable: ${name}`)
  return match[1]
}

function relativeLuminance(hex: string): number {
  const channels = hex.slice(1).match(/.{2}/g)
  if (!channels) throw new Error(`Invalid color: ${hex}`)

  const [red, green, blue] = channels.map((channel) => {
    const value = Number.parseInt(channel, 16) / 255
    return value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4
  })

  return 0.2126 * red + 0.7152 * green + 0.0722 * blue
}

function contrastRatio(first: string, second: string): number {
  const firstLuminance = relativeLuminance(first)
  const secondLuminance = relativeLuminance(second)
  const lighter = Math.max(firstLuminance, secondLuminance)
  const darker = Math.min(firstLuminance, secondLuminance)
  return (lighter + 0.05) / (darker + 0.05)
}

describe('light-only Monet palette', () => {
  const root = getBlock(':root')
  const darkFallback = getBlock(':root.dark')

  it('keeps instructional and body text readable on themed surfaces', () => {
    const placeholder = getVariable(root, '--md-sys-color-placeholder')
    const surface = getVariable(root, '--md-sys-color-surface')
    const container = getVariable(root, '--md-sys-color-surface-container')
    const bodyText = getVariable(root, '--md-sys-color-on-surface-variant')
    const background = getVariable(root, '--md-sys-color-background')

    expect(contrastRatio(placeholder, surface)).toBeGreaterThanOrEqual(4.5)
    expect(contrastRatio(placeholder, container)).toBeGreaterThanOrEqual(4.5)
    expect(contrastRatio(bodyText, background)).toBeGreaterThanOrEqual(4.5)
  })

  it('keeps menu paper distinct from input surfaces and keeps keyboard focus visible', () => {
    expect(root).toContain('--select-surface: var(--md-sys-color-surface)')
    // Borderless style: inputs are a tinted field with no outline, while
    // menus float on paper with a soft drop.
    const fill = getVariable(root, '--theme-fill')
    expect(fill).not.toBe(getVariable(root, '--md-sys-color-surface'))
    expect(root).toContain('--control-line: transparent')
    expect(root).toMatch(/--theme-elevation-3: 0 2px 6px [^;]+, 0 24px 48px/)
    expect(contrastRatio(getVariable(root, '--md-sys-color-placeholder'), fill)).toBeGreaterThanOrEqual(4.5)
    expect(contrastRatio(getVariable(root, '--md-sys-color-placeholder'), getVariable(root, '--theme-fill-hover'))).toBeGreaterThanOrEqual(4.5)
    for (const surface of ['surface', 'surface-container', 'surface-container-high', 'primary']) {
      const fill = getVariable(root, `--md-sys-color-${surface}`)
      expect(contrastRatio(getVariable(root, '--md-sys-color-on-surface'), fill)).toBeGreaterThanOrEqual(4.5)
      expect(contrastRatio(getVariable(root, '--md-sys-color-on-primary-container'), fill)).toBeGreaterThanOrEqual(3)
    }
  })

  it('reserves the green resting tint for Use; other key actions are quiet until hovered', () => {
    expect(getBlock('.key-action-use', keyCard)).toContain('background: #f2f8ef')
    expect(getBlock('.key-action-use', keyCard)).toContain('color: #386344')
    expect(contrastRatio('#386344', '#f2f8ef')).toBeGreaterThanOrEqual(4.5)
    for (const [tone, fill, ink] of [
      ['use', '#e4f0df', '#284331'], ['neutral', '#f8f1db', '#7e5600'],
      ['warning', '#fef3c7', '#92400e'], ['success', '#e4f0df', '#2e5038'], ['danger', '#fee2e2', '#b91c1c']
    ]) {
      const hover = getBlock(`.key-action-${tone}:hover`, keyCard)
      expect(hover).toContain(`background: ${fill}`)
      expect(hover).toContain(`color: ${ink}`)
      expect(contrastRatio(ink, fill)).toBeGreaterThanOrEqual(4.5)
    }
    expect(keyCard).not.toMatch(/control-selected|btn-danger-soft/)
  })

  it('keeps dark text readable on the gold accent (avatars, markers, badges)', () => {
    const primary = getVariable(root, '--md-sys-color-primary')
    const onPrimary = getVariable(root, '--md-sys-color-on-primary')

    expect(contrastRatio(onPrimary, primary)).toBeGreaterThanOrEqual(4.5)
  })

  it('gives every resting control one shared fill and hover', () => {
    expect(root).toContain('--control-surface: var(--theme-fill)')
    expect(root).toContain('--control-hover: var(--theme-fill-hover)')
    expect(getBlock('.btn-secondary')).toContain('background-color: var(--control-surface)')
    expect(getBlock('.btn-secondary:hover:not(:disabled)')).toContain('background-color: var(--control-hover)')
    expect(getBlock('.input, .control-field')).toContain('background-color: var(--control-surface)')
    expect(styleSource).toMatch(/\.select-trigger, \.menu-trigger,\s+select, select\.input \{[^}]*background-color: var\(--control-surface\);/)
    expect(styleSource).toContain(':where(.menu-trigger):not(.input, .select-trigger, .btn) { background-color: transparent; }')
    expect(getBlock('.btn-ghost:hover:where(:not(:disabled))')).toContain('background-color: var(--control-surface)')
  })

  it('makes primary actions and selected states ink, never a gold fill', () => {
    const ink = getVariable(root, '--md-sys-color-on-surface')
    const paper = getVariable(root, '--md-sys-color-surface')
    const inkHover = getVariable(root, '--theme-ink-hover')

    const primary = getBlock('.btn-primary')
    expect(primary).toContain('background-color: var(--md-sys-color-on-surface)')
    expect(primary).toContain('color: var(--md-sys-color-surface)')
    expect(primary).not.toMatch(/primary-400|--md-sys-color-primary|inset/)
    const hover = getBlock('.btn-primary:hover:not(:disabled)')
    expect(hover).toContain('background-color: var(--theme-ink-hover)')
    expect(hover).toContain('transform: translateY(-1px)')
    expect(contrastRatio(paper, ink)).toBeGreaterThanOrEqual(4.5)
    expect(contrastRatio(paper, inkHover)).toBeGreaterThanOrEqual(4.5)

    // Disabled primaries still read as disabled through the shared .btn opacity.
    expect(getBlock('.btn')).toContain('disabled:opacity-50')

    expect(root).toContain('--control-selected: var(--md-sys-color-on-surface)')
    expect(root).toContain('--control-selected-ink: var(--md-sys-color-surface)')
    expect(styleSource).toMatch(/:is\(\.control-selected, \.switch-on, [^)]+\)\[class\][^{]*\{\s*background-color: var\(--control-selected\);/)
  })

  it('keeps button motion under reduced motion, only shorter', () => {
    const start = styleSource.indexOf('Reduced motion keeps the colour fades')
    expect(start).toBeGreaterThan(-1)
    const block = styleSource.slice(start, styleSource.indexOf('.card-glass', start))
    expect(block).toContain('transition-duration: 150ms')
    expect(block).toContain('translateY(-0.5px)')
    expect(block).not.toContain('transform: none')
  })

  it('keeps stale dark mode state on the same light palette', () => {
    const names = [
      '--md-sys-color-background',
      '--md-sys-color-surface',
      '--md-sys-color-surface-container',
      '--md-sys-color-primary',
      '--md-sys-color-placeholder',
    ]

    for (const name of names) {
      expect(getVariable(darkFallback, name)).toBe(getVariable(root, name))
    }
  })

  it('globally applies the placeholder token', () => {
    expect(styleSource).toMatch(/input::placeholder,\s*textarea::placeholder/)
    expect(styleSource).toContain('color: var(--md-sys-color-placeholder) !important;')
  })

  it('clears only whole pale semantic border tokens, never strong status borders', () => {
    const start = styleSource.indexOf('Pale tinted notices keep their fill')
    expect(start).toBeGreaterThan(-1)
    const rule = styleSource.slice(start, styleSource.indexOf('}', start))
    // A substring match such as [class*='border-red-50'] would also hit
    // border-red-500 and focus:border-blue-500, hiding error outlines.
    expect(rule).not.toMatch(/\[class\*='border-[a-z]+-(50|100|200)'\]/)
    expect(rule).toContain("[class~='border-red-50']")
    expect(rule).toContain("[class~='border-amber-200']")
    expect(rule).toContain(':not(.animate-spin)')
    expect(rule).toContain(":not([class*='focus:border-'])")
  })

  it('keeps success toasts garden green and info toasts brand gold', () => {
    const toneAccent = (tone: string) => {
      const match = toastSource.match(new RegExp(`\\.toast-tone-${tone}\\s*\\{[^}]*--toast-accent:\\s*(#[0-9a-f]{6})`, 'i'))
      if (!match) throw new Error(`Missing toast accent: ${tone}`)
      return match[1].toLowerCase()
    }

    expect(toneAccent('success')).toBe('#5c9865')
    expect(toneAccent('info')).toBe(getVariable(root, '--md-sys-color-primary').toLowerCase())
    expect(toastSource).not.toContain('#39c5bb')
  })

  it('draws toasts as paper cards with readable tone badges and no outline or side bar', () => {
    const card = getBlock('.toast-card', toastSource)
    expect(card).toContain('background: #fffef8')
    expect(card).toContain('0 2px 6px rgb(86 52 6 / 0.06)')
    expect(card).toContain('0 18px 40px -20px rgb(86 52 6 / 0.38)')
    expect(card).not.toMatch(/inset|0 0 0 1px|border(-left)?:|outline:/)
    expect(toastSource).not.toMatch(/border-left|inset [2-4]px 0 0/)

    for (const [tone, wash, ink] of [
      ['success', '#e4f0df', '#386344'], ['error', '#fde4e4', '#a1202f'],
      ['warning', '#fdf0cf', '#8a5300'], ['info', '#f6efd8', '#7e5600']
    ]) {
      const block = getBlock(`.toast-tone-${tone}`, toastSource)
      expect(block).toContain(`--toast-wash: ${wash}`)
      expect(block).toContain(`--toast-ink: ${ink}`)
      expect(contrastRatio(ink, wash)).toBeGreaterThanOrEqual(4.5)
    }
    expect(getBlock('.toast-message-muted', toastSource)).toContain('color: #6b6045')
    expect(contrastRatio('#6b6045', '#fffef8')).toBeGreaterThanOrEqual(4.5)
  })

  it('keeps toast fades and a short slide under reduced motion', () => {
    const start = toastSource.indexOf('@media (prefers-reduced-motion: reduce)')
    expect(start).toBeGreaterThan(-1)
    const block = toastSource.slice(start)
    expect(block).toContain('opacity 220ms')
    expect(block).toContain('opacity 180ms')
    expect(block).toContain('translateY(-4px)')
    expect(block).not.toMatch(/transform: none|animation: none/)
  })
})
