<template>
  <!-- 设置页底部的保存栏：有未保存修改时高亮并吸附在底部 -->
  <div class="save-bar" :class="{ dirty }">
    <div class="sb-text">
      <template v-if="dirty"><CircleDot :size="14" />{{ t('components.saveBar.dirty') }}</template>
      <template v-else><CircleCheck :size="14" />{{ t('components.saveBar.saved') }}</template>
    </div>
    <div class="sb-ops">
      <el-button :disabled="!dirty" @click="$emit('reset')">{{ t('components.saveBar.undo') }}</el-button>
      <el-button type="primary" :icon="Save" :disabled="!dirty" :loading="saving" @click="$emit('save')">{{ t('components.saveBar.save') }}</el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { CircleCheck, CircleDot, Save } from 'lucide-vue-next'

const { t } = useI18n()

defineProps<{ dirty: boolean; saving?: boolean }>()
defineEmits<{ save: []; reset: [] }>()
</script>

<style scoped>
.save-bar {
  position: sticky;
  bottom: 12px;
  z-index: 5;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--g-space-5);
  margin-top: var(--g-space-6);
  padding: var(--g-space-4) var(--g-space-5) var(--g-space-4) var(--g-space-6);
  border-radius: var(--g-radius);
  border: 1px solid var(--g-border);
  background: var(--el-bg-color);
  box-shadow: var(--g-shadow-sm);
  transition: border-color var(--g-dur) var(--g-ease), box-shadow var(--g-dur) var(--g-ease);
}
.save-bar.dirty {
  border-color: var(--el-color-primary-light-5);
  box-shadow: var(--g-shadow-md), 0 8px 24px -12px color-mix(in srgb, var(--el-color-primary) 45%, transparent);
}
.sb-text {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  font-size: var(--g-fs-md);
  color: var(--el-text-color-secondary);
}
.dirty .sb-text {
  color: var(--g-text-primary);
  font-weight: 500;
}
.sb-ops {
  display: flex;
  gap: var(--g-space-3);
}
.sb-ops .el-button + .el-button {
  margin-left: 0;
}
@media (max-width: 767.98px) {
  .save-bar {
    flex-wrap: wrap;
    bottom: 8px;
  }
  /* 手机上没有修改时收成一行细条：不吸底、不显示（本来就不可用的）按钮，不遮住表单最后几项；有修改时再吸底展开 */
  .save-bar:not(.dirty) {
    position: static;
    padding: var(--g-space-2) var(--g-space-5);
    box-shadow: none;
  }
  .save-bar:not(.dirty) .sb-ops {
    display: none;
  }
  .sb-ops {
    width: 100%;
  }
  .sb-ops .el-button {
    flex: 1;
  }
}
</style>
