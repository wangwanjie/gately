<template>
  <!-- 设置 › 功能模块：按侧边栏分组列出可开关的模块，关闭后重启生效 -->
  <div v-if="form" id="sec-modules" class="g-card">
    <div class="g-card-head">
      <div class="g-card-title"><Blocks :size="16" />{{ t('settings.modules.title') }}</div>
    </div>
    <div class="g-card-body">
      <div class="form-help modules-desc"><el-tag size="small" type="warning">{{ t('settings.listen.needRestart') }}</el-tag> {{ t('settings.modules.desc') }}</div>
      <div v-for="g in groups" :key="g.titleKey" :id="g.anchor" class="module-group">
        <div class="module-group-title">{{ t(g.titleKey) }}</div>
        <div class="module-list">
          <div v-for="m in g.items" :key="m.id" class="module-row" :class="{ off: !m.on }">
            <component :is="m.icon" :size="18" class="module-icon" />
            <div class="module-text">
              <div class="module-name">{{ m.title }}</div>
              <div class="module-desc">{{ m.lockedBy ? t('settings.modules.requiredBy', { names: m.lockedBy }) : m.desc }}</div>
            </div>
            <el-switch :model-value="m.on" :disabled="!!m.lockedBy" :aria-label="m.title" @update:model-value="(v: string | number | boolean) => toggleModule(m.id, !!v)" />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { ArchiveRestore, Blocks } from 'lucide-vue-next'
import { navByModule, navGroups } from '../../nav'
import { lockedByIds, toggleModuleIds } from '../../settingsForm'
import { useSettingsStore } from './settingsStore'

const { t } = useI18n()
const { form, moduleLabel } = useSettingsStore()

// lockedBy 返回仍依赖该模块的开启模块名称（含管理界面 HTTPS），非空时不能关闭
function lockedBy(id: string): string {
  const f = form.value
  if (!f) {
    return ''
  }
  const names = lockedByIds(f.disabledModules, f.modules, id).map(moduleLabel)
  if (id === 'ssl' && f.httpsListen) {
    names.push(t('settings.modules.adminHttps'))
  }
  return names.join(t('settings.modules.separator'))
}

// 没有导航项的模块的说明文案
const extraDesc: Record<string, string> = { backup: 'settings.modules.backupDesc' }

// 按侧边栏分组排列；没有导航项的模块（如配置备份）归入系统分组
const groups = computed(() => {
  const all = form.value?.modules ?? []
  const off = form.value?.disabledModules ?? []
  const item = (id: string) => {
    const nav = navByModule(id)
    return {
      id,
      title: moduleLabel(id),
      icon: nav?.icon ?? ArchiveRestore,
      desc: nav?.descKey ? t(nav.descKey) : extraDesc[id] ? t(extraDesc[id]) : '',
      on: !off.includes(id),
      lockedBy: off.includes(id) ? '' : lockedBy(id),
    }
  }
  const placed = new Set<string>()
  const list = navGroups
    .map((g) => {
      const items = g.items.filter((i) => i.moduleId && all.some((m) => m.id === i.moduleId)).map((i) => item(i.moduleId as string))
      items.forEach((i) => placed.add(i.id))
      return { titleKey: g.titleKey, items }
    })
    .filter((g) => g.items.length > 0)
  const rest = all.filter((m) => !placed.has(m.id)).map((m) => item(m.id))
  const system = list.find((g) => g.titleKey === 'nav.groups.system')
  if (system) {
    system.items.push(...rest)
  } else if (rest.length) {
    list.push({ titleKey: 'nav.groups.system', items: rest })
  }
  // 分组锚点用于页内导航
  return list.map((g) => ({ ...g, anchor: 'sec-mod-' + g.titleKey.split('.').pop() }))
})

// toggleModule 切换模块开关；开启时连同它依赖的模块一起开启
function toggleModule(id: string, on: boolean) {
  const f = form.value
  if (!f) {
    return
  }
  f.disabledModules = toggleModuleIds(f.disabledModules, f.modules, id, on)
}

// 供父组件生成锚点导航
defineExpose({ groups })
</script>

<style scoped>
.modules-desc {
  margin: 0 0 var(--g-space-2);
}
.module-group {
  scroll-margin-top: calc(var(--g-sticky-top) + 56px);
}
.module-group-title {
  font-size: var(--g-fs-sm);
  font-weight: 600;
  color: var(--el-text-color-secondary);
  padding: var(--g-space-5) 0 var(--g-space-3);
}
.module-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: var(--g-space-4);
}
.module-row {
  display: flex;
  align-items: center;
  gap: var(--g-space-5);
  padding: var(--g-space-4) var(--g-space-5);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
  transition: background-color var(--g-dur-fast) var(--g-ease);
}
.module-row:hover {
  background: var(--g-hover-bg);
}
.module-row.off .module-icon,
.module-row.off .module-name {
  color: var(--el-text-color-placeholder);
}
.module-icon {
  flex-shrink: 0;
  color: var(--g-text-primary);
}
.module-text {
  flex: 1;
  min-width: 0;
}
.module-name {
  font-size: var(--g-fs-base);
  font-weight: 500;
}
.module-desc {
  font-size: var(--g-fs-sm);
  line-height: 1.5;
  color: var(--el-text-color-secondary);
}
@media (max-width: 767.98px) {
  .module-list {
    grid-template-columns: 1fr;
  }
}
</style>
