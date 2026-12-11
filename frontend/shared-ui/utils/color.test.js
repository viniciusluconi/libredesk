import { describe, expect, it } from 'vitest'
import { contrastRatio, getContrastingHSL } from './color'

const WHITE = '0 0% 98%'
const DARK = '240 7% 11%'

describe('getContrastingHSL', () => {
  it('keeps white text on mid-tone brand blues that reach 3:1', () => {
    expect(contrastRatio('#2781F6', '#FFFFFF')).toBeGreaterThan(3)
    expect(getContrastingHSL('#2781F6')).toBe(WHITE)
    expect(getContrastingHSL('#216BD4')).toBe(WHITE)
    expect(getContrastingHSL('#0B2236')).toBe(WHITE)
  })

  it('uses dark text on light colors where white falls below 3:1', () => {
    expect(getContrastingHSL('#7AC0FF')).toBe(DARK)
    expect(getContrastingHSL('#FFD400')).toBe(DARK)
    expect(getContrastingHSL('#ffffff')).toBe(DARK)
  })

  it('accepts short hex', () => {
    expect(getContrastingHSL('#000')).toBe(WHITE)
    expect(getContrastingHSL('fff')).toBe(DARK)
  })
})
