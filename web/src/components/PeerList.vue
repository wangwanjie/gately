<template>
  <!-- 组网节点列表容器：hint 插槽放在列表上方的说明，默认插槽放 PeerRow -->
  <div class="peers">
    <div v-if="$slots.hint" class="form-help"><slot name="hint" /></div>
    <slot />
  </div>
</template>

<script setup lang="ts">
defineSlots<{ default?(): unknown; hint?(): unknown }>()
</script>

<style scoped>
.peers {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-0);
  margin-top: var(--g-space-5);
}
</style>
