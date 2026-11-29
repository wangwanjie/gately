// 分路径后端的 h2c 选项：upstreamH2c 未设置沿用站点，true/false 覆盖站点设置。
// 界面用三个取值表示：inherit（沿用站点）、on（开启）、off（关闭）。

export interface H2cHolder {
  upstreamH2c?: boolean | null
}

export type H2cMode = 'inherit' | 'on' | 'off'

// h2cMode 把路径上的 upstreamH2c 转成界面取值；null 与未设置都视为沿用站点
export function h2cMode(loc: H2cHolder): H2cMode {
  if (loc.upstreamH2c === true) {
    return 'on'
  }
  return loc.upstreamH2c === false ? 'off' : 'inherit'
}

// setH2cMode 把界面取值写回路径；沿用站点时删除字段，保存的配置里不留 null
export function setH2cMode(loc: H2cHolder, mode: string) {
  if (mode === 'on') {
    loc.upstreamH2c = true
  } else if (mode === 'off') {
    loc.upstreamH2c = false
  } else {
    delete loc.upstreamH2c
  }
}
