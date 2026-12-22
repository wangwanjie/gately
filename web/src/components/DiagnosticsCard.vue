<template>
  <el-card shadow="never" class="diag">
    <!-- 诊断页已有同名页头，那里不再显示卡片标题 -->
    <template v-if="!hideTitle" #header>
      <div class="head">
        <span class="title"><Stethoscope :size="16" />{{ t('diagnostics.title') }}</span>
      </div>
    </template>

    <p class="desc">{{ t('diagnostics.desc') }}</p>

    <div class="lists">
      <div class="col ok">
        <div class="col-title"><ShieldCheck :size="14" />{{ t('diagnostics.includeTitle') }}</div>
        <ul>
          <li>{{ t('diagnostics.in1') }}</li>
          <li>{{ t('diagnostics.in2') }}</li>
          <li>{{ t('diagnostics.in3') }}</li>
          <li>{{ t('diagnostics.in4') }}</li>
        </ul>
      </div>
      <div class="col no">
        <div class="col-title"><ShieldOff :size="14" />{{ t('diagnostics.excludeTitle') }}</div>
        <ul>
          <li>{{ t('diagnostics.ex1') }}</li>
          <li>{{ t('diagnostics.ex2') }}</li>
          <li>{{ t('diagnostics.ex3') }}</li>
          <li>{{ t('diagnostics.ex4', { tag: '<redacted>' }) }}</li>
        </ul>
      </div>
    </div>

    <div class="opts">
      <el-switch v-model="withLogs" />
      <div>
        <div class="opt-title">{{ t('diagnostics.withLogs') }}</div>
        <div class="meta">{{ t('diagnostics.logsHint') }}</div>
      </div>
    </div>
    <el-alert type="info" :closable="false" show-icon :title="t('diagnostics.note')" class="note" />

    <div class="ops">
      <el-button :icon="Eye" :loading="previewing" @click="openPreview">{{ t('diagnostics.preview') }}</el-button>
      <el-button type="primary" :icon="Download" :loading="downloading" @click="download">{{ t('diagnostics.download') }}</el-button>
      <el-button tag="a" :href="`${REPO}/issues/new`" target="_blank" rel="noopener" :icon="MessageSquare" class="issue-btn">{{ t('diagnostics.openIssue') }}</el-button>
    </div>

    <el-dialog v-model="previewOpen" :title="t('diagnostics.previewTitle')" width="900px" top="6vh" class="diag-dialog">
      <div class="meta hint">{{ t('diagnostics.previewHint') }}</div>
      <div class="viewer">
        <div class="files">
          <button v-for="f in files" :key="f.name" type="button" class="file" :class="{ active: f.name === current?.name }" @click="current = f">
            <FileText :size="13" />
            <span class="fname mono">{{ f.name }}</span>
            <span class="fsize">{{ formatSize(f.size) }}</span>
          </button>
        </div>
        <pre class="content mono">{{ current?.content }}</pre>
      </div>
    </el-dialog>
  </el-card>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import { useI18n } from 'vue-i18n'
import { Download, Eye, FileText, MessageSquare, ShieldCheck, ShieldOff, Stethoscope } from 'lucide-vue-next'
import { api } from '../api'

interface PreviewFile {
  name: string
  size: number
  content: string
}

// hideTitle 为 true 时不显示卡片标题（所在页面的页头已是同一标题）
defineProps<{ hideTitle?: boolean }>()

const { t } = useI18n()

const REPO = 'https://github.com/wangwanjie/gately'
const withLogs = ref(true)
const previewing = ref(false)
const downloading = ref(false)
const previewOpen = ref(false)
const files = ref<PreviewFile[]>([])
const current = ref<PreviewFile>()

function query(extra = '') {
  return `?logs=${withLogs.value ? 1 : 0}${extra}`
}

function formatSize(n: number) {
  if (n < 1024) {
    return `${n} B`
  }
  return `${(n / 1024).toFixed(1)} KB`
}

async function openPreview() {
  previewing.value = true
  try {
    const res = await api.get<{ files: PreviewFile[] }>(`/api/system/diagnostics${query('&preview=1')}`)
    files.value = res.files
    current.value = res.files[0]
    previewOpen.value = true
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    previewing.value = false
  }
}

async function download() {
  downloading.value = true
  try {
    const resp = await fetch(`/api/system/diagnostics${query()}`, { credentials: 'same-origin' })
    if (!resp.ok) {
      const body = await resp.text()
      let msg = t('diagnostics.downloadFailed', { status: resp.status })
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
    const name = m ? decodeURIComponent(m[1]) : `gately-diagnostics-${new Date().toISOString().slice(0, 10)}.zip`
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
</script>

<style scoped>
.diag {
  margin-bottom: var(--g-space-6);
}
.title {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-2);
  font-weight: 600;
}
.desc {
  margin: 0 0 var(--g-space-5);
  font-size: var(--g-fs-md);
  line-height: 1.7;
  color: var(--el-text-color-regular);
}
.lists {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: var(--g-space-5);
}
.col {
  padding: var(--g-space-5) var(--g-space-5);
  border-radius: var(--g-radius);
  border: 1px solid var(--g-border);
  font-size: var(--g-fs-md);
  line-height: 1.7;
}
.col ul {
  margin: var(--g-space-2) 0 0;
  padding-left: var(--g-space-6);
  color: var(--el-text-color-regular);
}
.col-title {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  font-weight: 600;
}
.col.ok .col-title {
  color: var(--el-color-success);
}
.col.no .col-title {
  color: var(--el-color-danger);
}
.opts {
  display: flex;
  align-items: center;
  gap: var(--g-space-5);
  margin-top: var(--g-space-6);
}
.opt-title {
  font-size: var(--g-fs-base);
  font-weight: 600;
}
.note {
  margin-top: var(--g-space-5);
}
.ops {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-4);
  margin-top: var(--g-space-6);
}
.ops .el-button + .el-button {
  margin-left: 0;
}
.issue-btn {
  text-decoration: none;
}
.hint {
  margin-bottom: var(--g-space-4);
}
.viewer {
  display: grid;
  grid-template-columns: 240px minmax(0, 1fr);
  gap: var(--g-space-5);
  height: 62vh;
}
.files {
  display: flex;
  flex-direction: column;
  gap: var(--g-space-0);
  overflow: auto;
}
.file {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  padding: var(--g-space-2) var(--g-space-3);
  border: none;
  border-radius: var(--g-radius-xs);
  background: transparent;
  color: var(--el-text-color-regular);
  font-size: var(--g-fs-sm);
  cursor: pointer;
  text-align: left;
}
.file:hover {
  background: var(--el-fill-color-light);
}
.file.active {
  color: var(--g-text-primary);
  background: var(--el-color-primary-light-9);
}
.fname {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.fsize {
  color: var(--el-text-color-placeholder);
}
.content {
  margin: 0;
  padding: var(--g-space-5);
  overflow: auto;
  font-size: var(--g-fs-sm);
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-all;
  border-radius: var(--g-radius);
  border: 1px solid var(--g-border);
  background: var(--el-fill-color-lighter);
}

@media (max-width: 767.98px) {
  .lists {
    grid-template-columns: 1fr;
  }
  .viewer {
    grid-template-columns: 1fr;
    grid-template-rows: auto minmax(0, 1fr);
    height: 70vh;
  }
  .files {
    max-height: 120px;
  }
}
</style>
