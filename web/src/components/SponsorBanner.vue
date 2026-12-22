<template>
  <!-- 赞助提示：只在概览页、只对管理员显示；用满 30 天后提示一次，关闭后升级且满 60 天再提示，点「我已赞助」不再提示 -->
  <div v-if="visible" class="sponsor-banner" role="note">
    <Heart :size="18" class="sb-icon" />
    <span class="sb-text">{{ t('layout.sponsor.text') }}</span>
    <div class="sb-actions">
      <el-button size="small" type="warning" tag="a" :href="url" target="_blank" rel="noopener" @click="dismiss(false)">
        {{ t('layout.sponsor.go') }}
      </el-button>
      <el-button size="small" text @click="dismiss(true)">{{ t('layout.sponsor.done') }}</el-button>
      <el-button size="small" text @click="dismiss(false)">{{ t('layout.sponsor.later') }}</el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Heart } from 'lucide-vue-next'
import { api, type UpdateInfo } from '../api'
import { showSponsor, sponsorUrl, SPONSOR_DISMISS_KEY, SPONSOR_FIRST_KEY } from '../sponsorBanner'

const { t, locale } = useI18n()
const version = ref('')
const dismissRaw = ref(localStorage.getItem(SPONSOR_DISMISS_KEY) ?? '')

// 首次打开管理界面时记下时间，作为「用了多久」的起点
let first = Number(localStorage.getItem(SPONSOR_FIRST_KEY))
if (!(first > 0)) {
  first = Date.now()
  localStorage.setItem(SPONSOR_FIRST_KEY, String(first))
}

const visible = computed(() => showSponsor({ version: version.value, first, dismiss: dismissRaw.value, now: Date.now() }))
const url = computed(() => sponsorUrl(locale.value))

// dismiss 记下关闭时的版本与时间；forever 表示已赞助，不再提示。点「去赞助」也算关闭，避免反复出现
function dismiss(forever: boolean) {
  dismissRaw.value = JSON.stringify({ version: version.value, at: Date.now(), forever })
  localStorage.setItem(SPONSOR_DISMISS_KEY, dismissRaw.value)
}

onMounted(async () => {
  try {
    // 与升级提示读同一个本地缓存接口，只为拿到当前版本号，不访问网络
    const u = await api.get<UpdateInfo>('/api/system/update/state')
    version.value = u.current
  } catch {
    // 读取失败时不显示
  }
})
</script>

<style scoped>
.sponsor-banner {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--g-space-4);
  padding: var(--g-space-4) var(--g-space-5);
  margin-bottom: var(--g-space-6);
  border-radius: var(--g-radius);
  border: 1px solid var(--el-color-warning-light-5);
  background: var(--el-color-warning-light-9);
  font-size: var(--g-fs-md);
  line-height: 1.5;
}
.sb-icon {
  flex-shrink: 0;
  color: var(--el-color-danger);
}
.sb-text {
  flex: 1;
  min-width: 200px;
}
.sb-actions {
  display: flex;
  align-items: center;
  gap: var(--g-space-1);
}
</style>
