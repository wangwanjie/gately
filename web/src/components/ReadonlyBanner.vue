<template>
  <!-- 只读查看说明：只读账号登录后在页面顶部说明可以浏览和搜索、不能修改；可关闭，本次会话不再显示 -->
  <el-alert
    v-if="isReadonly && !dismissed"
    type="info"
    show-icon
    class="readonly-banner"
    data-test="readonly-banner"
    :title="t('viewState.readonlyHint')"
    @close="dismiss"
  />
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { isReadonly } from '../nav'

const KEY = 'gately.readonlyBannerClosed'
const { t } = useI18n()

function readClosed(): boolean {
  try {
    return sessionStorage.getItem(KEY) === '1'
  } catch {
    return false
  }
}

const dismissed = ref(readClosed())

function dismiss() {
  dismissed.value = true
  try {
    sessionStorage.setItem(KEY, '1')
  } catch {
    // 隐私模式等无法写入时只在本页关闭
  }
}
</script>

<style scoped>
.readonly-banner {
  margin-bottom: var(--g-space-5);
}
</style>
