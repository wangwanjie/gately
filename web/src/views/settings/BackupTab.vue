<template>
  <!-- 设置 › 备份与迁移：Lucky 配置导入、下载备份、从备份恢复、定时备份 -->
  <div>
    <div id="sec-import" class="g-card">
      <div class="g-card-head">
        <div class="g-card-title"><Import :size="16" />{{ t('settings.import.title') }}</div>
      </div>
      <div class="g-card-body">
        <i18n-t keypath="settings.import.desc" tag="p" class="desc">
          <template #dir><span class="mono code">/app/conf</span></template>
          <template #lkcf><span class="mono code">*.lkcf</span></template>
          <template #zip><span class="mono code">.zip</span></template>
        </i18n-t>
        <el-upload v-model:file-list="files" :auto-upload="false" multiple accept=".lkcf,.zip" drag class="upload">
          <UploadCloud :size="32" :stroke-width="1.5" class="upload-icon" />
          <i18n-t keypath="settings.import.drag" tag="div" class="upload-text">
            <template #click><em>{{ t('settings.import.dragClick') }}</em></template>
          </i18n-t>
          <div class="meta">{{ t('settings.import.dragHint') }}</div>
        </el-upload>
        <div class="keep-enable">
          <el-switch v-model="keepEnable" />
          <div>
            <div class="ke-title">{{ t('settings.import.keepEnableTitle') }}</div>
            <i18n-t keypath="settings.import.keepEnableDesc" tag="div" class="ke-desc">
              <template #bold><b>{{ t('settings.import.keepEnableBold') }}</b></template>
            </i18n-t>
          </div>
        </div>
        <div class="ops">
          <el-button :icon="Eye" :disabled="!files.length" :loading="busy && !importing" @click="runImport(true)">{{ t('settings.import.preview') }}</el-button>
          <el-button type="primary" :icon="Import" :disabled="!files.length || !previewed || imported" :loading="importing" @click="confirmImport">{{ t('settings.import.confirmImport') }}</el-button>
          <span v-if="previewed && !imported" class="meta">{{ t('settings.import.previewDone') }}</span>
          <span v-if="imported" class="text-ok ops-done"><CircleCheck :size="14" />{{ t('settings.import.imported') }}</span>
        </div>

        <div v-for="r in results" :key="r.file" class="result">
          <div class="result-file"><FileText :size="14" /><span class="mono">{{ r.file }}</span></div>
          <el-alert v-if="r.error" type="error" :title="r.error" :closable="false" show-icon />
          <el-alert v-else-if="!r.reports.length" type="info" :title="t('settings.import.noModules')" :closable="false" show-icon />
          <el-table v-else :data="r.reports" size="small" row-key="module" class="result-table">
            <el-table-column type="expand" width="32">
              <template #default="{ row }">
                <ul v-if="row.warnings?.length" class="warns">
                  <li v-for="w in row.warnings" :key="w">{{ w }}</li>
                </ul>
                <div v-else class="meta warns">{{ t('settings.import.noWarnings') }}</div>
              </template>
            </el-table-column>
            <el-table-column prop="title" :label="t('settings.import.colModule')" min-width="90" />
            <el-table-column prop="found" :label="t('settings.import.colFound')" width="60" align="right" />
            <el-table-column :label="imported ? t('settings.import.imported') : t('settings.import.colImportable')" width="70" align="right">
              <template #default="{ row }"><b>{{ row.imported }}</b></template>
            </el-table-column>
            <el-table-column :label="t('settings.import.colWarnings')" width="70" align="right">
              <template #default="{ row }">
                <span v-if="row.warnings?.length" class="warn-count">{{ row.warnings.length }}</span>
                <span v-else class="muted">0</span>
              </template>
            </el-table-column>
          </el-table>
        </div>
      </div>
    </div>

    <div class="grid-2">
      <div id="sec-backup" class="g-card">
        <div class="g-card-head">
          <div class="g-card-title"><DownloadCloud :size="16" />{{ t('settings.backup.title') }}</div>
        </div>
        <div class="g-card-body">
          <p class="desc">{{ t('settings.backup.desc') }}</p>
          <el-button type="primary" plain :icon="Download" :loading="downloading" @click="downloadBackup">{{ t('settings.backup.download') }}</el-button>
        </div>
      </div>
      <div id="sec-restore" class="g-card">
        <div class="g-card-head">
          <div class="g-card-title"><UploadCloud :size="16" />{{ t('settings.restore.title') }}</div>
        </div>
        <div class="g-card-body">
          <i18n-t keypath="settings.restore.desc" tag="p" class="desc">
            <template #bold><b>{{ t('settings.restore.descBold') }}</b></template>
          </i18n-t>
          <div class="restore-row">
            <label class="file-btn">
              <FileArchive :size="14" />
              <span>{{ restoreFile ? restoreFile.name : t('settings.restore.pickFile') }}</span>
              <input type="file" accept=".zip,.enc" @change="onRestorePick" />
            </label>
            <SecretInput v-if="restoreFile?.name.endsWith('.enc')" v-model="restorePassword" :placeholder="t('settings.restore.passwordPlaceholder')" class="restore-pw" />
            <el-button type="danger" :icon="ArchiveRestore" :disabled="!restoreFile" :loading="restoring" @click="confirmRestore">{{ t('settings.restore.button') }}</el-button>
          </div>
          <el-checkbox v-model="restoreKeepAccount" class="restore-keep">{{ t('settings.restore.keepAccount') }}</el-checkbox>
          <p class="desc restore-keep-hint">{{ t('settings.restore.keepAccountHint') }}</p>
        </div>
      </div>
    </div>

    <!-- 配置备份模块关闭时隐藏定时备份 -->
    <BackupSchedule v-if="moduleEnabled('backup')" />
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { ElMessage, ElMessageBox, type UploadUserFile } from 'element-plus'
import { ArchiveRestore, CircleCheck, Download, DownloadCloud, Eye, FileArchive, FileText, Import, UploadCloud } from 'lucide-vue-next'
import { api, type ImportFileResult } from '../../api'
import { confirmRestoreChanges } from '../../changePreview'
import { moduleEnabled } from '../../nav'
import BackupSchedule from '../../components/BackupSchedule.vue'
import SecretInput from '../../components/SecretInput.vue'

const emit = defineEmits<{ restored: [] }>()
const { t } = useI18n()

// ---------- Lucky 导入 ----------
const files = ref<UploadUserFile[]>([])
const results = ref<ImportFileResult[]>([])
const keepEnable = ref(false)
const busy = ref(false)
const importing = ref(false)
const previewed = ref(false)
const imported = ref(false)

// 文件列表或启用选项变化后需要重新预览
watch([files, keepEnable], () => {
  previewed.value = false
  imported.value = false
  results.value = []
})

// importTotal 统计各文件可导入（或已导入）的对象数
function importTotal(r: ImportFileResult[]): number {
  return r.reduce((n, f) => n + f.reports.reduce((m, x) => m + x.imported, 0), 0)
}

async function runImport(dryRun: boolean) {
  const fd = new FormData()
  for (const f of files.value) {
    if (f.raw) {
      fd.append('files', f.raw, f.name)
    }
  }
  const q = new URLSearchParams()
  if (dryRun) {
    q.set('dryRun', '1')
  }
  if (keepEnable.value) {
    q.set('enable', '1')
  }
  busy.value = true
  importing.value = !dryRun
  try {
    const qs = q.toString()
    const r = await api.post<ImportFileResult[]>(`/api/import/lucky${qs ? '?' + qs : ''}`, fd)
    results.value = r
    previewed.value = true
    imported.value = !dryRun
    if (!dryRun) {
      ElMessage.success(t('settings.import.done', { total: importTotal(r) }))
    }
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    busy.value = false
    importing.value = false
  }
}

async function confirmImport() {
  const total = importTotal(results.value)
  try {
    await ElMessageBox.confirm(
      keepEnable.value ? t('settings.import.confirmKeep', { total }) : t('settings.import.confirmDisabled', { total }),
      t('settings.import.confirmImport'),
      { type: keepEnable.value ? 'warning' : 'info', confirmButtonText: t('settings.import.confirmButton'), cancelButtonText: t('common.cancel') },
    )
  } catch {
    return
  }
  await runImport(false)
}

// ---------- 备份与恢复 ----------
const downloading = ref(false)
const restoreFile = ref<File>()
const restorePassword = ref('')
// 恢复时保留当前管理员账号（不用备份中的 account.json 覆盖）
const restoreKeepAccount = ref(false)
const restoring = ref(false)

async function downloadBackup() {
  downloading.value = true
  try {
    const resp = await fetch('/api/system/backup', { credentials: 'same-origin' })
    if (!resp.ok) {
      const body = await resp.text()
      let msg = t('settings.backup.downloadFailed', { status: resp.status })
      try {
        msg = JSON.parse(body).error ?? msg
      } catch {
        // 非 JSON 错误响应保持默认提示
      }
      throw new Error(msg)
    }
    const blob = await resp.blob()
    const cd = resp.headers.get('Content-Disposition') ?? ''
    const m = /filename\*?=(?:UTF-8'')?"?([^";]+)"?/i.exec(cd)
    const name = m ? decodeURIComponent(m[1]) : `gately-backup-${new Date().toISOString().slice(0, 10)}.zip`
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = name
    document.body.appendChild(a)
    a.click()
    a.remove()
    window.setTimeout(() => URL.revokeObjectURL(url), 1000)
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    downloading.value = false
  }
}

function onRestorePick(e: Event) {
  restoreFile.value = (e.target as HTMLInputElement).files?.[0]
}

// restoreForm 组装恢复与预检共用的表单数据
function restoreForm(file: File): FormData {
  const fd = new FormData()
  fd.append('file', file, file.name)
  if (restorePassword.value) {
    fd.append('password', restorePassword.value)
  }
  if (restoreKeepAccount.value) {
    fd.append('keepAccount', '1')
  }
  return fd
}

async function confirmRestore() {
  const file = restoreFile.value
  if (!file) {
    return
  }
  // 确认口令随当前语言变化
  const confirmWord = t('settings.restore.word')
  // 先预检：显示恢复后将新增、修改、删除哪些对象；预检接口不可用时沿用原有确认
  if ((await confirmRestoreChanges(restoreForm(file), t('explain.restore.continue'))) === false) {
    return
  }
  try {
    await ElMessageBox.prompt(t('settings.restore.confirm', { name: file.name, word: confirmWord }), t('settings.restore.title'), {
      type: 'warning',
      confirmButtonText: t('settings.restore.confirmButton'),
      cancelButtonText: t('common.cancel'),
      confirmButtonClass: 'el-button--danger',
      inputPlaceholder: confirmWord,
      inputValidator: (v: string) => v === confirmWord || t('settings.restore.inputHint', { word: confirmWord }),
    })
  } catch {
    return
  }
  restoring.value = true
  try {
    const r = await api.post<{ restored: number; previous: string }>('/api/system/restore', restoreForm(file))
    ElMessage.success(t('settings.restore.success', { count: r.restored, previous: r.previous }))
    emit('restored')
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    restoring.value = false
  }
}
</script>

<style scoped>
.upload :deep(.el-upload-dragger) {
  padding: var(--g-space-7) var(--g-space-6);
  border-radius: var(--g-radius);
}
.upload-icon {
  color: var(--g-text-primary);
}
.upload-text {
  margin-top: var(--g-space-2);
  font-size: var(--g-fs-base);
  color: var(--el-text-color-regular);
}
.upload-text em {
  color: var(--g-text-primary);
  font-style: normal;
}
.keep-enable {
  display: flex;
  gap: var(--g-space-5);
  align-items: flex-start;
  margin-top: var(--g-space-5);
  padding: var(--g-space-5) var(--g-space-5);
  border-radius: var(--g-radius-sm);
  background: var(--el-fill-color-light);
}
.ke-title {
  font-weight: 500;
}
.ke-desc {
  margin-top: var(--g-space-0);
  font-size: var(--g-fs-sm);
  line-height: 1.6;
  color: var(--el-text-color-secondary);
}
.ke-desc b {
  color: var(--el-color-warning);
  font-weight: 600;
}
.ops {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--g-space-3) var(--g-space-4);
  margin: var(--g-space-5) 0 var(--g-space-1);
}
.ops .el-button + .el-button {
  margin-left: 0;
}
.ops-done {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-1);
  font-size: var(--g-fs-md);
}
.result {
  margin-top: var(--g-space-6);
}
.result-file {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
  margin-bottom: var(--g-space-2);
  word-break: break-all;
}
.result-table {
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius-sm);
}
.warns {
  margin: 0;
  padding: var(--g-space-1) var(--g-space-6) var(--g-space-1) 36px;
  font-size: var(--g-fs-sm);
  line-height: 1.7;
  color: var(--el-color-warning-dark-2, var(--el-color-warning));
}
.warn-count {
  display: inline-block;
  min-width: 20px;
  padding: 0 var(--g-space-2);
  border-radius: var(--g-radius-pill);
  background: var(--el-color-warning-light-9);
  color: var(--el-color-warning);
  font-weight: 600;
  text-align: center;
}
.restore-row {
  display: flex;
  gap: var(--g-space-3);
  flex-wrap: wrap;
}
.restore-pw {
  width: 180px;
}
.restore-keep {
  margin-top: var(--g-space-4);
  height: auto;
  white-space: normal;
}
.restore-keep-hint {
  margin: var(--g-space-0) 0 0 var(--g-space-7);
  font-size: var(--g-fs-sm);
}
.file-btn {
  flex: 1;
  min-width: 0;
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-2);
  /* 跟随 Element 控件高度，手机端与旁边的密码框、按钮同为 40px */
  height: var(--el-component-size);
  padding: 0 var(--g-space-5);
  border: 1px dashed var(--el-border-color);
  border-radius: var(--g-radius-sm);
  font-size: var(--g-fs-md);
  color: var(--el-text-color-regular);
  cursor: pointer;
  overflow: hidden;
}
.file-btn span {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.file-btn:hover {
  border-color: var(--el-color-primary);
  color: var(--g-text-primary);
}
.file-btn input {
  display: none;
}
@media (max-width: 767.98px) {
  .restore-pw {
    width: 100%;
  }
}
</style>
