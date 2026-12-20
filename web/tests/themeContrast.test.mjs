// 主题对比度（WCAG 2.1 AA）：全部内置配色 × 亮暗两种模式，以及自定义强调色的自动前景色。
import test from 'node:test'
import assert from 'node:assert/strict'
import { checks, contrast } from '../scripts/check-theme-contrast.mjs'
import {
  ACCENT_PRESETS,
  accentTextColor,
  buildThemeVars,
  contrastRatio,
  customizeTheme,
  foregroundOn,
  primaryTint,
  resolveTheme,
  themeFamilies,
} from '../src/themes.ts'

const modes = ['light', 'dark']

test('内置色系共 15 个，每个都能解析出亮色与暗色两套调色板', () => {
  assert.equal(themeFamilies.length, 15)
  for (const f of themeFamilies) {
    for (const dark of [false, true]) {
      const t = resolveTheme(f, dark)
      assert.ok(t.primary, `${f.id} ${dark ? 'dark' : 'light'} 缺少调色板`)
    }
  }
})

test('每个内置调色板的全部对比度检查达标（正文 4.5，界面元素 3）', () => {
  let total = 0
  for (const f of themeFamilies) {
    for (const mode of modes) {
      const p = f[mode]
      if (!p) {
        continue
      }
      for (const [name, fg, bg, min] of checks(p, mode === 'dark')) {
        total++
        assert.ok(contrast(fg, bg) >= min, `${f.id}/${mode} ${name}: ${contrast(fg, bg).toFixed(2)} < ${min}`)
      }
    }
  }
  assert.ok(total >= 600, `检查项过少：${total}`)
})

test('主色按钮悬停与按下态的背景上，前景色同样达到 4.5:1', () => {
  for (const f of themeFamilies) {
    for (const dark of [false, true]) {
      const t = resolveTheme(f, dark)
      const vars = buildThemeVars(t)
      assert.ok(contrastRatio(vars['--g-on-primary'], vars['--g-on-primary-hover-bg']) >= 4.5 && contrastRatio(vars['--g-on-primary'], vars['--g-on-primary-active-bg']) >= 4.5, `${f.id}/${dark ? 'dark' : 'light'} 悬停/按下态`)
    }
  }
})

test('foregroundOn：白色够用选白色，否则选近黑色，任意颜色都达标', () => {
  assert.equal(foregroundOn('#0b5f4f'), '#ffffff')
  assert.equal(foregroundOn('#ffff00'), '#111827')
  assert.equal(foregroundOn('#ffffff'), '#111827')
  assert.equal(foregroundOn('#000000'), '#ffffff')
  const hex = (n) => n.toString(16).padStart(2, '0')
  let worst = 99
  for (let r = 0; r <= 255; r += 15) {
    for (let g = 0; g <= 255; g += 15) {
      for (let b = 0; b <= 255; b += 15) {
        const bg = `#${hex(r)}${hex(g)}${hex(b)}`
        worst = Math.min(worst, contrastRatio(foregroundOn(bg), bg))
      }
    }
  }
  assert.ok(worst >= 4.5, `最差对比度 ${worst.toFixed(2)}`)
})

test('自定义强调色：预设与网格取样在每个色系、亮暗模式下前景与文字色都达标', () => {
  const hex = (n) => n.toString(16).padStart(2, '0')
  const accents = [...ACCENT_PRESETS]
  for (let r = 0; r <= 255; r += 51) {
    for (let g = 0; g <= 255; g += 51) {
      for (let b = 0; b <= 255; b += 51) {
        accents.push(`#${hex(r)}${hex(g)}${hex(b)}`)
      }
    }
  }
  for (const f of themeFamilies) {
    for (const dark of [false, true]) {
      for (const a of accents) {
        const t = customizeTheme(resolveTheme(f, dark), a, '')
        const vars = buildThemeVars(t)
        const where = `${f.id}/${dark ? 'dark' : 'light'}/${a}`
        assert.ok(contrastRatio(vars['--g-on-primary'], t.primary) >= 4.5, `${where} 按钮前景`)
        const txt = vars['--g-text-primary']
        for (const bg of [t.card, t.page, t.sidebar, primaryTint(t, dark)]) {
          assert.ok(contrastRatio(txt, bg) >= 4.5, `${where} 主色文字 ${txt} on ${bg}`)
        }
        assert.equal(txt, accentTextColor(t, dark))
        assert.ok(contrastRatio(vars['--g-text-primary-hover'], t.card) >= 4.5, `${where} 悬停文字`)
      }
    }
  }
})

test('主色本身够深时文字色原样使用主色；不够时向正文色靠拢', () => {
  const t = resolveTheme(themeFamilies.find((f) => f.id === 'github'), false)
  assert.equal(accentTextColor(t, false), t.primary)
  const light = customizeTheme(t, '#ffe066', '')
  assert.notEqual(accentTextColor(light, false), '#ffe066')
})
