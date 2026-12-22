// 网络唤醒设备编辑表单的纯函数（供 WOL.vue 与单元测试使用）。

// 新建设备的默认值：端口 9（discard），每次唤醒发送 3 个魔术包，广播地址留空为自动
export const WOL_DEFAULT_PORT = 9
export const WOL_DEFAULT_REPEAT = 3

interface WolAdvanced {
  broadcastIps: string[] | null
  port: number
  repeat: number
}

// wolAdvancedDiffs 返回高级设置（广播地址、端口、发送次数）是否与默认值不同，供折叠区计数与自动展开
export function wolAdvancedDiffs(d: WolAdvanced): boolean[] {
  return [(d.broadcastIps ?? []).length > 0, d.port !== WOL_DEFAULT_PORT, d.repeat !== WOL_DEFAULT_REPEAT]
}
