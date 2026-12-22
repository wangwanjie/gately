<template>
  <!-- 组网节点列表的一行（Tailscale、NetBird、EasyTier、WireGuard 共用）：状态、名称与标签、地址、右侧指标、行内操作 -->
  <div class="peer">
    <slot name="status" />
    <div class="peer-main">
      <div class="peer-name">
        <slot />
        <slot name="tags" />
      </div>
      <div v-if="$slots.sub" class="peer-sub mono"><slot name="sub" /></div>
    </div>
    <div v-if="$slots.aside" class="peer-aside mono"><slot name="aside" /></div>
    <slot name="actions" />
  </div>
</template>

<script setup lang="ts">
defineSlots<{
  // status 为状态徽标；默认插槽为节点名称；tags 为名称后的小标签
  status?(): unknown
  default?(): unknown
  tags?(): unknown
  // sub 为地址等次要信息（等宽字体）；aside 为延迟、流量等右侧指标；actions 为行内按钮
  sub?(): unknown
  aside?(): unknown
  actions?(): unknown
}>()
</script>

<style scoped>
.peer {
  display: flex;
  align-items: center;
  gap: var(--g-space-5);
  padding: var(--g-space-3) 0;
  border-bottom: 1px solid var(--g-border);
}
.peer:last-child {
  border-bottom: none;
}
.peer-main {
  flex: 1;
  min-width: 0;
}
.peer-name {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-2);
  font-weight: 500;
  overflow-wrap: anywhere;
}
.peer-sub,
.peer-aside {
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.peer-sub {
  overflow-wrap: anywhere;
}
.peer-aside {
  text-align: right;
  white-space: nowrap;
}
/* 窄屏时右侧指标单独占一行，避免挤压节点地址 */
@media (max-width: 640px) {
  .peer {
    flex-wrap: wrap;
    row-gap: var(--g-space-1);
  }
  .peer-main {
    flex: 1 1 0;
  }
  .peer-aside {
    flex-basis: 100%;
    display: flex;
    gap: var(--g-space-6);
    text-align: left;
  }
}
</style>
