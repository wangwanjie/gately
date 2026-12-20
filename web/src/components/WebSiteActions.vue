<template>
  <!-- 站点行操作：桌面保持原有的图标按钮；手机上只留「编辑」与「更多」，其余操作（含删除）收进下拉，避免小图标挤在一起误触 -->
  <template v-if="!isMobile">
    <el-button v-if="running" text size="small" :icon="BarChart3" :title="t('web.stats')" @click="emit('stats')">{{ t('web.stats') }}</el-button>
    <el-button v-if="running" text size="small" :icon="Cable" :title="t('web.connections')" @click="emit('conns')">{{ t('web.connections') }}</el-button>
    <!-- 监听未运行时同样可以体检，体检会报告未运行的原因；体检接口需要写权限，只读时隐藏 -->
    <el-button v-if="!readonly" text size="small" :icon="Stethoscope" :title="t('siteDiag.actionHelp')" :aria-label="t('siteDiag.action')" @click="emit('diagnose')">{{ t('siteDiag.action') }}</el-button>
    <el-button v-if="!isDefault" text size="small" :icon="FileText" :title="t('web.siteLogs')" @click="emit('logs')">{{ t('web.siteLogs') }}</el-button>
    <el-button text size="small" :icon="readonly ? Eye : Pencil" :title="editText" @click="emit('edit')">{{ editText }}</el-button>
    <template v-if="!readonly">
    <el-button v-if="!isDefault" text size="small" :icon="CopyPlus" :title="t('web.copySite')" :aria-label="t('web.copySite')" @click="emit('copy')">{{ t('common.duplicate') }}</el-button>
    <el-popconfirm v-if="isDefault" :title="t('web.resetDefaultConfirm')" width="260" @confirm="emit('reset')">
      <template #reference>
        <el-button text size="small" type="danger" class="site-del" :icon="Trash2" :aria-label="t('common.reset')" :title="t('common.reset')" />
      </template>
    </el-popconfirm>
    <el-popconfirm v-else :title="t('web.deleteSiteConfirm')" @confirm="emit('remove')">
      <template #reference>
        <el-button text size="small" type="danger" class="site-del" :icon="Trash2" :aria-label="t('web.deleteSite')" :title="t('web.deleteSite')" />
      </template>
    </el-popconfirm>
    </template>
  </template>
  <template v-else>
    <el-button class="keep-label" size="small" :icon="readonly ? Eye : Pencil" data-test="site-edit" @click="emit('edit')">{{ editText }}</el-button>
    <el-dropdown trigger="click" placement="bottom-end" @command="onCommand">
      <el-button class="keep-label" size="small" :icon="Ellipsis" :aria-label="t('ux3.moreActions')" data-test="site-more">{{ t('common.more') }}</el-button>
      <template #dropdown>
        <el-dropdown-menu>
          <el-dropdown-item v-if="running" command="stats" :icon="BarChart3">{{ t('web.stats') }}</el-dropdown-item>
          <el-dropdown-item v-if="running" command="conns" :icon="Cable">{{ t('web.connections') }}</el-dropdown-item>
          <el-dropdown-item v-if="!readonly" command="diagnose" :icon="Stethoscope">{{ t('siteDiag.action') }}</el-dropdown-item>
          <el-dropdown-item v-if="!isDefault" command="logs" :icon="FileText">{{ t('web.siteLogs') }}</el-dropdown-item>
          <el-dropdown-item v-if="!isDefault && !readonly" command="copy" :icon="CopyPlus">{{ t('common.duplicate') }}</el-dropdown-item>
          <el-dropdown-item v-if="isDefault && !readonly" command="reset" divided class="danger-item" :icon="Trash2">{{ t('common.reset') }}</el-dropdown-item>
          <el-dropdown-item v-else-if="!readonly" command="remove" divided class="danger-item" :icon="Trash2">{{ t('web.deleteSite') }}</el-dropdown-item>
        </el-dropdown-menu>
      </template>
    </el-dropdown>
  </template>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ElMessageBox } from 'element-plus'
import { computed } from 'vue'
import { BarChart3, Cable, CopyPlus, Eye, FileText, Ellipsis, Pencil, Stethoscope, Trash2 } from 'lucide-vue-next'
import { useIsMobile } from '../composables/useIsMobile'

// readonly 为只读账号：「编辑」变为「查看」，隐藏复制、删除与重置
const props = defineProps<{ running?: boolean; isDefault?: boolean; readonly?: boolean }>()
const emit = defineEmits<{ stats: []; conns: []; diagnose: []; logs: []; edit: []; copy: []; remove: []; reset: [] }>()
const { t } = useI18n()
const isMobile = useIsMobile()
const editText = computed(() => (props.readonly ? t('viewState.view') : t('common.edit')))

// 下拉里的删除与重置没有气泡确认，先弹出确认框再执行；取消时不做任何事
async function onCommand(cmd: string) {
  if (cmd === 'remove' || cmd === 'reset') {
    try {
      await ElMessageBox.confirm(cmd === 'remove' ? t('web.deleteSiteConfirm') : t('web.resetDefaultConfirm'), cmd === 'remove' ? t('web.deleteSite') : t('common.reset'), { type: 'warning' })
    } catch {
      return
    }
  }
  switch (cmd) {
    case 'stats':
      emit('stats')
      break
    case 'conns':
      emit('conns')
      break
    case 'diagnose':
      emit('diagnose')
      break
    case 'logs':
      emit('logs')
      break
    case 'copy':
      emit('copy')
      break
    case 'remove':
      emit('remove')
      break
    case 'reset':
      emit('reset')
      break
  }
}
</script>

<style scoped>
:deep(.danger-item),
.danger-item {
  color: var(--g-text-danger);
}
</style>
