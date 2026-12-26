<template>
  <!-- 维护计划编辑弹窗：选择站点或后端地址、设定时段，底部实时列出会受影响的站点 -->
  <el-dialog v-model="visible" :title="form.key ? t('maintenance.edit') : t('maintenance.add')" width="600px" :fullscreen="isMobile" :before-close="guard.beforeClose" data-test="maintenance-dialog">
    <el-form ref="formRef" :model="form" :rules="rules" label-width="130px" :label-position="labelPosition" @submit.prevent>
      <el-form-item :label="t('common.name')" prop="name"><el-input v-model="form.name" maxlength="64" data-test="maintenance-name" /></el-form-item>
      <el-form-item :label="t('maintenance.sites')" prop="sites">
        <el-select v-model="form.sites" multiple filterable clearable class="full" :placeholder="t('maintenance.sitesPlaceholder')" data-test="maintenance-sites">
          <el-option-group v-for="g in siteGroups" :key="g.name" :label="g.name">
            <el-option v-for="s in g.items" :key="s.value" :label="s.label" :value="s.value" />
          </el-option-group>
        </el-select>
      </el-form-item>
      <el-form-item :label="t('maintenance.backends')" prop="backends">
        <el-select v-model="form.backends" multiple filterable allow-create default-first-option clearable :reserve-keyword="false" class="full" placeholder="192.168.1.10, 192.168.1.10:8080" data-test="maintenance-backends">
          <el-option v-for="b in backends" :key="b.value" :label="b.value" :value="b.value">
            <span class="mono">{{ b.value }}</span>
            <span class="opt-sites">{{ b.sites.join(t('uptime.separator')) }}</span>
          </el-option>
        </el-select>
        <div class="form-help">{{ t('maintenance.backendsHelp') }}</div>
      </el-form-item>
      <el-form-item :label="t('maintenance.matched')">
        <div v-if="matched.length" class="tags" data-test="maintenance-preview">
          <el-tag v-for="s in matched" :key="s.value" size="small" effect="plain">{{ s.listener }} / {{ s.label }}</el-tag>
        </div>
        <span v-else class="meta">{{ t('maintenance.matchedNone') }}</span>
      </el-form-item>
      <ScheduleFields :form="form" :zone-label="zoneLabel" />
      <el-form-item :label="t('maintenance.force')">
        <el-switch v-model="form.force" data-test="maintenance-force" />
        <div class="form-help">{{ t('maintenance.forceHelp') }}</div>
      </el-form-item>
      <el-form-item :label="t('common.remark')"><el-input v-model="form.remark" maxlength="200" /></el-form-item>
      <el-form-item :label="t('common.enable')"><el-switch v-model="form.enable" /></el-form-item>
    </el-form>
    <template #footer>
      <EditFooter :saving="saving" @cancel="guard.close()" @save="save" />
    </template>
  </el-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { api } from '../api'
import EditFooter from './EditFooter.vue'
import ScheduleFields from './ScheduleFields.vue'
import { useEditGuard } from '../composables/useEditGuard'
import { useFormLayout } from '../composables/useIsMobile'
import { useSchedule } from '../composables/useSchedule'
import { validateForm } from '../composables/useFormValidate'
import { cleanSchedule } from '../maintSchedule'
import { backendOptions, backendText, defaultPlan, matchedSites, parseBackend, type MaintenancePlan, type SiteOption } from '../maintenance'

const props = defineProps<{ plan: MaintenancePlan; sites: SiteOption[]; zoneLabel: string }>()
const emit = defineEmits<{ saved: [] }>()
const visible = defineModel<boolean>({ default: false })
const { t } = useI18n()
const { scheduleRules } = useSchedule()
const { isMobile, labelPosition } = useFormLayout()
const formRef = ref<FormInstance>()
const form = ref<MaintenancePlan>(defaultPlan())
const saving = ref(false)
const guard = useEditGuard({ visible, value: () => form.value })

watch(visible, (v) => {
  if (v) {
    form.value = { ...props.plan, sites: [...props.plan.sites], backends: [...props.plan.backends], days: [...props.plan.days] }
  }
})

// 站点与后端地址满足一项即可：填了后端地址后，撤掉站点上的必填提示
watch(() => form.value.sites.length + form.value.backends.length, (n) => {
  if (n) {
    formRef.value?.clearValidate(['sites'])
  }
})

const siteGroups = computed(() => {
  const groups = new Map<string, SiteOption[]>()
  for (const s of props.sites) {
    groups.set(s.listener, [...(groups.get(s.listener) ?? []), s])
  }
  return [...groups].map(([name, items]) => ({ name, items }))
})
const backends = computed(() => backendOptions(props.sites))
const matched = computed(() => matchedSites(form.value, props.sites))

function check(fn: () => string) {
  return [{ validator: (_r: unknown, _v: unknown, cb: (e?: Error) => void) => { const msg = fn(); cb(msg ? new Error(msg) : undefined) }, trigger: 'change' }]
}

const rules = computed<FormRules>(() => ({
  name: check(() => (form.value.name.trim() ? '' : t('maintenance.nameRequired'))),
  sites: check(() => (form.value.sites.length || form.value.backends.length ? '' : t('maintenance.targetRequired'))),
  backends: check(() => {
    const bad = form.value.backends.find((b) => !parseBackend(b))
    return bad === undefined ? '' : t('maintenance.backendInvalid', { value: bad })
  }),
  ...scheduleRules(() => form.value),
}))

async function save() {
  if (!(await validateForm(formRef.value))) {
    return
  }
  saving.value = true
  try {
    const { key, ...body } = form.value
    const out = cleanSchedule({ ...body, name: body.name.trim(), backends: [...new Set(body.backends.map(backendText))] })
    if (key) {
      await api.put(`/api/webservice/maintenance/${key}`, out)
    } else {
      await api.post('/api/webservice/maintenance', out)
    }
    visible.value = false
    ElMessage.success(t('common.saved'))
    emit('saved')
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.full {
  width: 100%;
}
.tags {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-2);
}
.tags :deep(.el-tag) {
  max-width: 100%;
  overflow: hidden;
}
.opt-sites {
  margin-left: var(--g-space-4);
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-sm);
}
</style>
