<template>
  <!-- 站点行操作：主操作直接放在行内（桌面为「统计」与「编辑」，手机只留「编辑」），其余操作（连接、体检、日志、复制、删除）收进「更多」，
       行内按钮少了就能始终显示文字，不再在窄桌面上退化成一排看不懂的小图标 -->
  <div class="site-acts">
    <el-button v-if="available && !isMobile" text size="small" :icon="BarChart3" :title="t('web.stats')" @click="emit('stats')">{{ t('web.stats') }}</el-button>
    <el-button class="keep-label" text size="small" :icon="readonly ? Eye : Pencil" :title="editText" data-test="site-edit" @click="emit('edit')">{{ editText }}</el-button>
    <el-dropdown trigger="click" placement="bottom-end" @command="onCommand">
      <el-button class="keep-label" text size="small" :icon="Ellipsis" :aria-label="t('ux3.moreActions')" data-test="site-more">{{ t('common.more') }}</el-button>
      <template #dropdown>
        <el-dropdown-menu>
          <!-- 统计与连接只对运行中的站点有数据：站点停用或监听未运行时照常列出但置灰，并直接写明原因，不再点进去才报错 -->
          <el-dropdown-item v-if="isMobile || !available" command="stats" :icon="BarChart3" :disabled="!available">
            {{ t('web.stats') }}<span v-if="!available" class="unavail-hint">{{ unavailText }}</span>
          </el-dropdown-item>
          <el-dropdown-item command="conns" :icon="Cable" :disabled="!available">
            {{ t('web.connections') }}<span v-if="!available" class="unavail-hint">{{ unavailText }}</span>
          </el-dropdown-item>
          <!-- 监听未运行时同样可以体检，体检会报告未运行的原因；体检接口需要写权限，只读时隐藏 -->
          <el-dropdown-item v-if="!readonly" command="diagnose" :icon="Stethoscope" :title="t('siteDiag.actionHelp')">{{ t('siteDiag.action') }}</el-dropdown-item>
          <el-dropdown-item v-if="!isDefault" command="logs" :icon="FileText">{{ t('web.siteLogs') }}</el-dropdown-item>
          <el-dropdown-item v-if="!isDefault && !readonly" command="copy" :icon="CopyPlus">{{ t('common.duplicate') }}</el-dropdown-item>
          <!-- 默认站点只能重置；删除的确认由父组件的影响确认弹窗负责（会列出引用该站点的告警规则） -->
          <el-dropdown-item v-if="isDefault && !readonly" command="reset" divided class="danger-item" :icon="Trash2">{{ t('common.reset') }}</el-dropdown-item>
          <el-dropdown-item v-else-if="!readonly" command="remove" divided class="danger-item" :icon="Trash2">{{ t('web.deleteSite') }}</el-dropdown-item>
        </el-dropdown-menu>
      </template>
    </el-dropdown>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ElMessageBox } from 'element-plus'
import { computed } from 'vue'
import { BarChart3, Cable, CopyPlus, Eye, FileText, Ellipsis, Pencil, Stethoscope, Trash2 } from 'lucide-vue-next'
import { useIsMobile } from '../composables/useIsMobile'

// readonly 为只读账号：「编辑」变为「查看」，隐藏复制、删除与重置；
// running 为所属监听是否运行，siteEnabled 为站点本身是否启用（未传时视为启用，兼容旧调用）
const props = withDefaults(defineProps<{ running?: boolean; siteEnabled?: boolean; isDefault?: boolean; readonly?: boolean }>(), { siteEnabled: true })
const emit = defineEmits<{ stats: []; conns: []; diagnose: []; logs: []; edit: []; copy: []; remove: []; reset: [] }>()
const { t } = useI18n()
const isMobile = useIsMobile()
const editText = computed(() => (props.readonly ? t('viewState.view') : t('common.edit')))
// available 为统计与连接是否有数据可看；不可用时说明原因：站点停用优先于监听未运行
const available = computed(() => !!props.running && props.siteEnabled)
const unavailText = computed(() => (!props.siteEnabled ? t('web.siteActionOff') : t('web.siteActionStopped')))

// 重置默认站点先弹出确认框再执行；删除的确认由父组件的影响确认负责
async function onCommand(cmd: string) {
  if (cmd === 'reset') {
    try {
      await ElMessageBox.confirm(t('web.resetDefaultConfirm'), t('common.reset'), { type: 'warning' })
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
.site-acts {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: var(--g-space-0);
}
.site-acts :deep(.el-button + .el-button),
.site-acts :deep(.el-dropdown) {
  margin-left: 0;
}
:deep(.danger-item),
.danger-item {
  color: var(--g-text-danger);
}
/* 不可用原因跟在菜单项文字后面，用小号次要色 */
.unavail-hint {
  margin-left: var(--g-space-2);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-placeholder);
}
</style>
