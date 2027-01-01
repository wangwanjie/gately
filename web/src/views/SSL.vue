<template>
  <div>
    <PageHeader :title="t('ssl.title')" doc="modules/ssl" :desc="t('ssl.desc')" :icon="ShieldCheck">
      <CompactToggle v-model="compact" />
      <ListTools :gl="gl" :placeholder="t('ssl.filterPlaceholder')" />
      <el-button v-if="!readonly" :icon="KeyRound" @click="credsVisible = true">{{ t('dnsCreds.title') }}</el-button>
      <el-button v-if="!readonly" :icon="SlidersHorizontal" @click="openSettings">{{ t('ssl.settingsTitle') }}</el-button>
      <el-button v-if="!readonly" type="primary" :icon="Plus" @click="openEditor()">{{ t('ssl.addCert') }}</el-button>
    </PageHeader>

    <ModuleBanner
      v-if="renewSettings && !renewSettings.enable && !readonly"
      :title="t('ssl.renewOffTitle')"
      :desc="t('ssl.renewOffDesc')"
      :action="t('ssl.renewOffAction')"
      :loading="enabling"
      @enable="enableRenew"
    />

    <!-- 首次加载完成前显示骨架屏，避免先闪出空状态 -->
    <ListSkeleton v-if="loading" />
    <GroupedList v-else :gl="gl" :error="loadError" @retry="load" :compact="compact" :empty-text="t('ssl.empty')">
      <template #empty>
        <el-button v-if="!readonly" type="primary" :icon="Plus" @click="openEditor()">{{ t('ssl.addCert') }}</el-button>
      </template>
      <template #item="{ it, item: c, sorting, bind }">
        <EntityCard v-bind="bind" dense :off="!c.enable" :compact="compact || sorting" :clickable="!sorting" :click-label="t('common.edit')" @open="openEditor(c)">
          <template #lead>
            <SortCheck v-if="sorting" :gl="gl" :id="it.id" />
            <el-switch v-else :model-value="c.enable" :disabled="readonly" :aria-label="t('common.toggleItem', { name: labelOf(c) || '-' })" @change="(v: string | number | boolean) => toggle(c, Boolean(v))" />
          </template>
          <template #title>
            <span>{{ c.name || c.remark || t('ssl.unnamed') }}</span>
            <el-tag size="small" effect="plain">{{ sourceText(c.source) }}</el-tag>
            <el-tag v-if="isShortLived(c)" size="small" effect="plain" type="warning">{{ t('ssl.shortLivedTag') }}</el-tag>
          </template>
          <template #status>
            <StatusBadge v-bind="certStatus(c)" />
          </template>
          <!-- 域名很多时只显示两行，点击展开；桌面端与其他字段同占一行 -->
          <Field :label="t('ssl.domain')" mono wide class="ssl-domain"><ClampText :text="domainsOf(c).join(', ') || '-'" /></Field>
          <Field :label="t('ssl.validUntil')">{{ validUntil(c) }}</Field>
          <Field :label="t('ssl.issuer')"><span class="one-line" :title="c.info?.issuer || ''">{{ c.info?.issuer || '-' }}</span></Field>
          <!-- 手机上更新时间并入底部操作栏左侧，省一行 -->
          <Field v-if="!isMobile" :label="t('ssl.updatedAt')">{{ c.updatedAt ? new Date(c.updatedAt).toLocaleString() : '-' }}</Field>
          <template v-if="!sorting && (c.enable && (c.state.lastError || c.state.mappingNote || c.state.nextRetry || enabledDeploys(c).length))" #extra>
            <div v-if="c.state.lastError" class="err-line"><ClampText :text="c.state.lastError" /></div>
            <div v-if="c.state.nextRetry" class="meta">{{ t('ssl.nextRetry', { time: new Date(c.state.nextRetry).toLocaleString() }) }}</div>
            <div v-if="c.state.mappingNote" class="meta">{{ c.state.mappingNote }}</div>
            <div v-for="d in enabledDeploys(c)" :key="d.index" class="deploy-line" :class="deployLine(c, d.index).cls">
              <span class="dot" />
              <span class="deploy-name">{{ deployTitle(d.deploy) }}</span>
              <span class="meta">{{ deployLine(c, d.index).text }}</span>
            </div>
          </template>
          <template v-if="isMobile && !sorting" #meta>
            <span class="one-line">{{ t('ux3c.updatedAt', { time: c.updatedAt ? new Date(c.updatedAt).toLocaleString() : '-' }) }}</span>
          </template>
          <template v-if="sorting" #actions>
            <SortMoves :gl="gl" :it="it" />
          </template>
          <!-- 手机：只保留续签（ACME）与编辑，其余收进「更多」；只读账号只看到查看与下载 -->
          <template v-else-if="isMobile" #actions>
            <el-button v-if="!readonly && c.source === 'acme'" text size="small" :icon="RotateCw" :disabled="c.state.obtaining || !c.enable" @click="renew(c)">{{ t('ssl.renew') }}</el-button>
            <el-button text size="small" :icon="readonly ? Eye : Pencil" @click="openEditor(c)">{{ editText }}</el-button>
            <MoreActions v-if="moreItems(c).length" :items="moreItems(c)" />
          </template>
          <template v-else #actions>
            <el-button v-if="!readonly && c.source === 'acme'" text size="small" :icon="RotateCw" :disabled="c.state.obtaining || !c.enable" @click="renew(c)">{{ t('ssl.renew') }}</el-button>
            <el-button v-if="!readonly && c.info && enabledDeploys(c).length" text size="small" :icon="Send" :loading="deploying === c.key" :disabled="!c.enable" @click="deployNow(c)">{{ t('ssl.deployNow') }}</el-button>
            <el-dropdown v-if="c.info" trigger="click" @command="(cmd: string) => download(c, cmd)">
              <el-button text size="small" :icon="Download">{{ t('common.download') }}</el-button>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="crt">{{ t('ssl.dlCrt') }}</el-dropdown-item>
                  <el-dropdown-item command="key">{{ t('ssl.dlKey') }}</el-dropdown-item>
                  <el-dropdown-item command="issuer" :disabled="!c.issuerPem">{{ t('ssl.dlIssuer') }}</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
            <el-button text size="small" :icon="readonly ? Eye : Pencil" @click="openEditor(c)">{{ editText }}</el-button>
            <el-button v-if="!readonly" text size="small" :icon="CopyPlus" @click="openEditor(c, true)">{{ t('common.duplicate') }}</el-button>
            <el-button text size="small" :icon="ScrollText" @click="openObjectLogs(logTarget(c))">{{ t('logx.object.menu') }}</el-button>
            <el-button v-if="c.source === 'acme'" text size="small" :icon="ListChecks" data-test="ssl-last-run" @click="openRun(c)">{{ t('logx.ssl.lastRun') }}</el-button>
            <el-button v-if="!readonly" text size="small" type="danger" :icon="Trash2" @click="remove(c)">{{ t('common.delete') }}</el-button>
          </template>
        </EntityCard>
      </template>
    </GroupedList>

    <LogCard url="/api/ssl/logs" :clearable="!readonly" />

    <el-dialog v-model="editorVisible" :title="readonly ? t('viewState.viewItem') : editing.key ? t('ssl.editCert') : t('ssl.addCert')" width="760px" top="5vh" :fullscreen="isMobile" :before-close="editorGuard.beforeClose">
      <CopyHint :from="copyFrom" secrets />
      <el-alert v-if="copyFrom && editing.source !== 'upload'" type="warning" :closable="false" show-icon :title="t('ssl.copyReissue')" class="copy-reissue" />
      <el-alert v-if="copyFrom && editing.deploys.length" type="warning" :closable="false" show-icon :title="t('ssl.copyDeploysOff')" class="copy-reissue" />
      <el-form ref="formRef" :model="editing" :rules="rules" label-width="130px" :label-position="labelPosition" :disabled="readonly" @submit.prevent>
        <el-form-item :label="t('ssl.source')">
          <el-radio-group v-model="editing.source" :disabled="!!editing.key">
            <el-radio-button value="acme">{{ t('ssl.sourceAcme') }}</el-radio-button>
            <el-radio-button value="upload">{{ t('ssl.sourceUpload') }}</el-radio-button>
            <el-radio-button value="file">{{ t('ssl.sourceFile') }}</el-radio-button>
            <el-radio-button v-if="fnos.available || editing.source === 'fnos'" value="fnos">{{ t('ssl.sourceFnos') }}</el-radio-button>
            <el-radio-button value="url">{{ t('ssl.sourceUrl') }}</el-radio-button>
          </el-radio-group>
        </el-form-item>

        <template v-if="editing.source === 'acme'">
          <el-form-item :label="t('ssl.domain')" prop="acme.domains" required>
            <el-input v-model="domainsText" type="textarea" :rows="2" :placeholder="t('ssl.domainsPlaceholder')" class="mono" />
          </el-form-item>
          <el-alert v-if="ipNeedsSetup" type="warning" :closable="false" show-icon class="http-tip" :title="t(editing.acme.ca === 'custom' ? 'ssl.ipCertTipCustom' : 'ssl.ipCertTip')">
            <el-button size="small" type="primary" link @click="applyIPCert">{{ t('ssl.ipCertApply') }}</el-button>
          </el-alert>
          <el-divider content-position="left">{{ t('ssl.verifyMethod') }}</el-divider>
          <el-form-item :label="t('ssl.challenge')">
            <el-radio-group v-model="editing.acme.challenge">
              <el-radio-button value="dns">{{ t('ssl.challengeDns') }}</el-radio-button>
              <el-radio-button value="http">{{ t('ssl.challengeHttp') }}</el-radio-button>
            </el-radio-group>
          </el-form-item>
          <template v-if="editing.acme.challenge === 'http'">
            <el-alert type="info" :closable="false" show-icon class="http-tip" :title="t('ssl.httpTip')" />
            <el-form-item :label="t('ssl.httpPort')">
              <el-input-number v-model="editing.acme.httpPort" :min="0" :max="65535" />
              <span class="help">{{ t('ssl.httpPortHelp') }}</span>
            </el-form-item>
          </template>
          <template v-else>
            <el-divider content-position="left">{{ t('ssl.dnsVerify') }}</el-divider>
            <DNSCredentialPicker
              v-model:mode="credMode"
              v-model:credential-key="credKey"
              :providers="providers"
              acme
              :readonly="readonly"
              :missing="credMissing"
              :save-as="saveCredAs"
              @select="onCredSelect"
            />
            <template v-if="credMode === 'inline'">
            <el-form-item :label="t('ssl.dnsProvider')">
              <el-select v-model="editing.acme.provider" class="w-260" @change="extra = {}">
                <el-option v-for="p in providers" :key="p.name" :label="p.title" :value="p.name" />
              </el-select>
              <el-link v-if="currentProvider?.docUrl" :href="currentProvider.docUrl" target="_blank" type="primary" class="cred-link">{{ t('ssl.getCredentials') }}</el-link>
            </el-form-item>
            <el-form-item v-if="currentProvider?.idLabel" :label="currentProvider.idLabel">
              <el-input v-model="editing.acme.credentials.id" />
            </el-form-item>
            <el-form-item v-if="currentProvider?.secretLabel" :label="currentProvider.secretLabel">
              <SecretInput v-model="editing.acme.credentials.secret" :placeholder="t('ssl.secretPlaceholder')" :reveal="secretOf(secretKey && `/api/ssl/certs/${secretKey}/secrets`, 'secret')" />
            </el-form-item>
            <el-form-item v-for="f in currentProvider?.extra ?? []" :key="f.key" :label="f.label">
              <!-- 有选项的附加字段（如 Cloudflare 的代理状态）用下拉选择 -->
              <!-- 空字符串是有效选项（如「不修改」），不能当作未选择；未设置时按空字符串显示 -->
              <el-select
                v-if="f.options?.length"
                :model-value="extra[f.key] ?? ''"
                :empty-values="[null, undefined]"
                @update:model-value="(v: string) => (extra[f.key] = v)"
              >
                <el-option v-for="o in f.options" :key="o.value" :label="o.label" :value="o.value" />
              </el-select>
              <el-input v-else v-model="extra[f.key]" :placeholder="f.placeholder" />
            </el-form-item>
            </template>
          </template>
          <!-- 邮箱、CA、密钥类型与 DNS 检查参数多数情况用默认值，收在「高级设置」里；有改动时打开编辑框会自动展开 -->
          <AdvancedToggle v-model="adv.open.value" :count="adv.count.value" />
          <div v-show="adv.open.value">
            <el-form-item :label="t('ssl.email')"><el-input v-model="editing.acme.email" :placeholder="t('ssl.emailPlaceholder')" /></el-form-item>
            <el-form-item :label="t('ssl.ca')">
              <el-select v-model="editing.acme.ca" class="w-260">
                <el-option label="Let's Encrypt" value="letsencrypt" />
                <el-option :label="t('ssl.caStaging')" value="letsencrypt-staging" />
                <el-option label="ZeroSSL" value="zerossl" />
                <el-option label="Google Trust Services" value="google" />
                <el-option :label="t('ssl.caCustom')" value="custom" />
              </el-select>
            </el-form-item>
            <el-form-item v-if="editing.acme.ca === 'custom'" :label="t('ssl.directoryUrl')">
              <el-input v-model="editing.acme.directoryUrl" placeholder="https://.../directory" />
            </el-form-item>
            <template v-if="['zerossl', 'google', 'custom'].includes(editing.acme.ca)">
              <el-form-item label="EAB Key ID"><el-input v-model="editing.acme.eabKid" /></el-form-item>
              <el-form-item label="EAB HMAC Key"><SecretInput v-model="editing.acme.eabHmac" :reveal="secretOf(secretKey && `/api/ssl/certs/${secretKey}/secrets`, 'eabHmac')" /></el-form-item>
            </template>
            <el-form-item :label="t('ssl.keyType')">
              <el-select v-model="editing.acme.keyType" class="w-160">
                <el-option label="ECC P-256" value="P256" />
                <el-option label="ECC P-384" value="P384" />
                <el-option label="RSA 2048" value="2048" />
                <el-option label="RSA 4096" value="4096" />
              </el-select>
            </el-form-item>
            <el-form-item :label="t('ssl.profile')">
              <!-- 空字符串表示 CA 默认配置，需作为有效值显示对应选项；也可输入 CA 支持的其他配置名 -->
              <el-select v-model="editing.acme.profile" class="w-260" filterable allow-create default-first-option :empty-values="[null, undefined]">
                <el-option :label="t('ssl.profileDefault')" value="" />
                <el-option :label="t('ssl.profileShortLived')" value="shortlived" />
              </el-select>
              <span class="help">{{ editing.acme.profile === 'shortlived' ? t('ssl.profileShortLivedHelp', { hours: renewHours }) : t('ssl.profileHelp') }}</span>
            </el-form-item>
            <el-form-item :label="t('ssl.network')">
              <!-- 限定签发时的出站网络：有 IPv6 地址但 IPv6 不通的主机选择仅 IPv4 -->
              <el-select v-model="editing.acme.network" class="w-160" :empty-values="[null, undefined]">
                <el-option :label="t('ssl.networkAuto')" value="" />
                <el-option :label="t('ssl.networkIpv4')" value="tcp4" />
                <el-option :label="t('ssl.networkIpv6')" value="tcp6" />
              </el-select>
              <span class="help">{{ t('ssl.networkHelp') }}</span>
            </el-form-item>
            <template v-if="editing.acme.challenge !== 'http'">
              <el-form-item :label="t('ssl.zone')"><el-input v-model="editing.acme.zone" :placeholder="t('ssl.zonePlaceholder')" /></el-form-item>
              <el-form-item :label="t('ssl.cname')">
                <el-checkbox v-model="editing.acme.disableCname">{{ t('ssl.disableCname') }}</el-checkbox>
                <span class="help">{{ t('ssl.cnameHelp') }}</span>
              </el-form-item>
              <el-form-item :label="t('ssl.resolvers')"><el-input v-model="resolversText" :placeholder="t('ssl.resolversPlaceholder')" /></el-form-item>
              <el-form-item :label="t('ssl.propagationTimeout')"><el-input-number v-model="editing.acme.propagationTimeout" :min="30" :max="3600" /></el-form-item>
              <el-form-item :label="t('ssl.propagationCheck')">
                <el-checkbox v-model="editing.acme.disableAuthoritativeCheck">{{ t('ssl.disableAuthCheck') }}</el-checkbox>
                <el-checkbox v-model="editing.acme.skipPropagationCheck">{{ t('ssl.skipCheck') }}</el-checkbox>
              </el-form-item>
            </template>
          </div>
        </template>

        <template v-if="editing.source === 'upload'">
          <el-form-item :label="t('ssl.certPem')" prop="certPem" required>
            <el-input v-model="editing.certPem" type="textarea" :rows="5" class="mono" :placeholder="t('ssl.certPemPlaceholder')" />
            <label class="file-pick"><Upload :size="14" />{{ t('ssl.readFromFile') }}<input type="file" accept=".pem,.crt,.cer" @change="(e) => readFile(e, 'certPem')" /></label>
          </el-form-item>
          <el-form-item :label="t('ssl.keyPem')" prop="keyPem" required>
            <el-input v-model="editing.keyPem" type="textarea" :rows="4" class="mono" :placeholder="t('ssl.keyPemPlaceholder')" />
            <label class="file-pick"><Upload :size="14" />{{ t('ssl.readFromFile') }}<input type="file" accept=".pem,.key" @change="(e) => readFile(e, 'keyPem')" /></label>
          </el-form-item>
        </template>

        <template v-if="editing.source === 'file'">
          <el-form-item :label="t('ssl.certPath')" prop="certFile" required><el-input v-model="editing.certFile" placeholder="/etc/ssl/example/fullchain.pem" /></el-form-item>
          <el-form-item :label="t('ssl.keyPath')" prop="keyFile" required><el-input v-model="editing.keyFile" placeholder="/etc/ssl/example/privkey.pem" /></el-form-item>
          <el-form-item label=" "><div class="form-help">{{ t('ssl.fileHelp') }}</div></el-form-item>
        </template>

        <template v-if="editing.source === 'url'">
          <el-form-item :label="t('ssl.certUrl')" prop="certUrl" required><el-input v-model="editing.certUrl" class="mono" placeholder="https://upstream.example.com/api/ssl/certs/example/download?type=pem" /></el-form-item>
          <el-form-item :label="t('ssl.keyUrl')" prop="keyUrl" required><el-input v-model="editing.keyUrl" class="mono" placeholder="https://upstream.example.com/api/ssl/certs/example/download?type=key" /></el-form-item>
          <el-form-item :label="t('ssl.urlHeaders')"><el-input v-model="editing.urlHeaders" type="textarea" :rows="2" class="mono" placeholder="Authorization: Bearer gtk_xxx" /></el-form-item>
          <el-form-item :label="t('ssl.urlProxy')"><ProxyInput v-model="editing.urlProxy" :owner="editing" /></el-form-item>
          <el-form-item label=" "><div class="form-help">{{ t('ssl.urlHelp') }}</div></el-form-item>
        </template>

        <template v-if="editing.source === 'fnos'">
          <el-form-item :label="t('ssl.fnosCert')" prop="fnosDomain" required>
            <el-select v-model="editing.fnosDomain" filterable :placeholder="t('ssl.fnosCertPlaceholder')" :no-data-text="t('ssl.fnosNoCerts')" style="width: 100%">
              <el-option v-for="c in fnosOptions" :key="c.domain" :label="c.domain" :value="c.domain">
                <span>{{ c.domain }}</span>
                <span v-if="c.notAfter" class="fnos-opt-note">{{ t('ssl.fnosValidUntil', { date: new Date(c.notAfter).toLocaleDateString() }) }}</span>
              </el-option>
            </el-select>
          </el-form-item>
          <el-form-item label=" ">
            <div class="form-help">{{ fnos.error || t('ssl.fnosHelp') }}</div>
          </el-form-item>
        </template>

        <el-form-item :label="t('ssl.displayName')">
          <el-input v-model="editing.name" maxlength="64" data-test="ssl-display-name" :placeholder="t('ssl.displayNamePlaceholder')" />
          <div class="form-help">{{ t('ssl.displayNameHelp') }}</div>
        </el-form-item>
        <el-form-item :label="t('ssl.fileName')">
          <el-input v-model="editing.remark" :placeholder="t('ssl.remarkPlaceholder')" />
          <div class="form-help">{{ t('ssl.fileNameHelp') }}</div>
        </el-form-item>
        <GroupInput v-model="editing.group" :groups="gl.groupNames.value" />
        <el-form-item :label="t('common.enable')"><el-switch v-model="editing.enable" /></el-form-item>
        <el-divider content-position="left">{{ t('ssl.mapping') }}</el-divider>
        <el-form-item :label="t('ssl.writeDir')"><el-switch v-model="editing.mapping.enable" /></el-form-item>
        <template v-if="editing.mapping.enable">
          <el-form-item :label="t('ssl.dir')"><el-input v-model="editing.mapping.dir" :placeholder="t('ssl.dirPlaceholder')" /></el-form-item>
          <el-form-item :label="t('ssl.postScript')">
            <el-input v-model="editing.mapping.script" type="textarea" :rows="3" class="mono" :placeholder="t('ssl.postScriptPlaceholder')" />
            <div class="form-help">{{ t('ssl.envHelp') }}</div>
          </el-form-item>
          <el-form-item :label="t('hookTest.label')">
            <HookTestButton
              kind="script"
              :disabled="!editing.mapping.script.trim()"
              :run="testScript"
            />
            <div class="form-help">{{ t('ssl.testScriptHelp') }}</div>
          </el-form-item>
        </template>
        <el-divider content-position="left">{{ t('ssl.deploy') }}</el-divider>
        <div class="form-help deploy-help">{{ t('ssl.deployHelp') }}</div>
        <div v-for="(d, i) in editing.deploys" :key="i" class="deploy-box">
          <div class="deploy-head">
            <el-switch v-model="d.enable" size="small" />
            <el-radio-group v-model="d.type" size="small">
              <el-radio-button value="local">{{ t('ssl.deployLocal') }}</el-radio-button>
              <!-- 经 SSH 部署依赖 Web 终端的连接，重启容器依赖 Docker 管理；定制构建没有对应模块时不提供，已保存的部署仍然显示 -->
              <el-radio-button v-if="moduleBuilt('webterminal') || d.type === 'ssh'" value="ssh">{{ t('ssl.deploySSH') }}</el-radio-button>
              <el-radio-button v-if="moduleBuilt('docker') || d.type === 'docker'" value="docker">{{ t('ssl.deployDocker') }}</el-radio-button>
              <el-radio-button v-if="moduleBuilt('storage') || d.type === 'storage'" value="storage">{{ t('ssl.deployStorage') }}</el-radio-button>
            </el-radio-group>
            <el-input v-model="d.remark" size="small" :placeholder="t('common.remark')" class="deploy-remark" />
            <el-button text type="danger" size="small" :icon="Trash2" :aria-label="t('ssl.deleteDeploy')" @click="editing.deploys.splice(i, 1)" />
          </div>
          <template v-if="d.type === 'ssh' || d.type === 'local' || d.type === 'storage'">
            <el-form-item v-if="d.type === 'ssh'" :label="t('ssl.deployConnection')">
              <el-select v-model="d.connection" filterable :placeholder="t('ssl.deployConnectionPlaceholder')" :no-data-text="t('ssl.deployNoConnections')" class="full">
                <el-option v-for="o in targets.ssh" :key="o.key" :label="o.name" :value="o.key">
                  <span>{{ o.name }}</span>
                  <span class="opt-meta mono">{{ o.host }}</span>
                  <span v-if="!o.trusted" class="opt-warn">{{ t('ssl.deployUntrusted') }}</span>
                </el-option>
              </el-select>
              <div v-if="d.connection && targets.ssh.find((o) => o.key === d.connection && !o.trusted)" class="form-help warn">{{ t('ssl.deployUntrustedHelp') }}</div>
            </el-form-item>
            <el-form-item v-if="d.type === 'storage'" :label="t('ssl.deployStorageMount')">
              <el-select v-model="d.connection" filterable :placeholder="t('ssl.deployStorageMountPlaceholder')" :no-data-text="t('ssl.deployNoStorages')" class="full">
                <el-option v-for="o in targets.storages" :key="o.key" :label="o.name" :value="o.key" :disabled="!o.enable || o.readOnly">
                  <span>{{ o.name }}</span>
                  <span class="opt-meta mono">{{ o.type }}</span>
                  <span v-if="!o.enable || o.readOnly" class="opt-warn">{{ o.readOnly ? t('ssl.deployStorageReadOnly') : t('ssl.deployStorageDisabled') }}</span>
                </el-option>
              </el-select>
            </el-form-item>
            <el-form-item :label="d.type === 'ssh' ? t('ssl.deployDir') : d.type === 'storage' ? t('ssl.deployStorageDir') : t('ssl.deployLocalDir')">
              <el-input v-model="d.dir" class="mono" :placeholder="d.type === 'storage' ? 'certs' : '/etc/nginx/certs'" />
              <div v-if="d.type === 'storage'" class="form-help warn">{{ t('ssl.deployStorageHelp') }}</div>
            </el-form-item>
            <el-form-item :label="t('ssl.deployFileNames')">
              <div class="deploy-names">
                <el-input v-model="d.certName" class="mono" :placeholder="defaultFileName('.crt')" />
                <el-input v-model="d.keyName" class="mono" :placeholder="defaultFileName('.key')" />
              </div>
              <div class="form-help">{{ t('ssl.deployFileNamesHelp') }}</div>
            </el-form-item>
            <el-form-item v-if="d.type !== 'storage'" :label="d.type === 'ssh' ? t('ssl.deployCommand') : t('ssl.deployLocalCommand')">
              <el-input v-model="d.command" type="textarea" :rows="2" class="mono" :placeholder="d.type === 'ssh' ? 'systemctl reload nginx' : 'docker exec nginx nginx -s reload'" />
              <div class="form-help">{{ d.type === 'ssh' ? t('ssl.deployCommandHelp') : t('ssl.deployLocalCommandHelp') }}</div>
            </el-form-item>
          </template>
          <el-form-item v-else :label="t('ssl.deployContainers')">
            <el-select v-model="d.containers" multiple filterable allow-create default-first-option :placeholder="t('ssl.deployContainersPlaceholder')" class="full">
              <el-option v-for="n in targets.containers" :key="n" :label="n" :value="n" />
            </el-select>
            <div class="form-help">{{ targets.containersError ? t('ssl.deployContainersError', { error: targets.containersError }) : t('ssl.deployContainersHelp') }}</div>
          </el-form-item>
        </div>
        <el-button size="small" :icon="Plus" @click="addDeploy">{{ t('ssl.addDeploy') }}</el-button>
      </el-form>
      <template #footer>
        <EditFooter :saving="saving" @cancel="editorGuard.close()" @save="save" />
      </template>
    </el-dialog>

    <DNSCredentialManager v-if="!readonly" v-model="credsVisible" @changed="dnsCreds.set" />

    <el-dialog v-model="settingsVisible" :title="t('ssl.settingsTitle')" width="520px" :fullscreen="isMobile" :before-close="settingsGuard.beforeClose">
      <el-form v-if="settings" :model="settings" label-width="170px" :label-position="labelPosition">
        <el-form-item :label="t('ssl.autoRenew')"><el-switch v-model="settings.enable" /></el-form-item>
        <el-form-item :label="t('ssl.renewBeforeDays')"><el-input-number v-model="settings.renewBeforeDays" :min="1" :max="60" /></el-form-item>
        <el-form-item :label="t('ssl.shortLivedHours')"><el-input-number v-model="settings.shortLivedRenewHours" :min="1" :max="80" /></el-form-item>
        <el-form-item :label="t('ssl.defaultEmail')"><el-input v-model="settings.defaultEmail" /></el-form-item>
      </el-form>
      <template #footer>
        <EditFooter @cancel="settingsGuard.close()" @save="saveSettings" />
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, type FormInstance, type FormRules } from 'element-plus'
import { CopyPlus, Download, Eye, KeyRound, ListChecks, Pencil, Plus, RotateCw, ScrollText, Send, ShieldCheck, SlidersHorizontal, Trash2, Upload } from 'lucide-vue-next'
import { api, errorText } from '../api'
import { isReadonly as readonly, moduleBuilt } from '../nav'
import EditFooter from '../components/EditFooter.vue'
import { useEditGuard } from '../composables/useEditGuard'
import { confirmImpact } from '../composables/useImpactConfirm'
import SecretInput from '../components/SecretInput.vue'
import ProxyInput from '../components/ProxyInput.vue'
import HookTestButton from '../components/HookTestButton.vue'
import { SECRET_MASK, fetchSecret, secretOf } from '../secrets'
import DNSCredentialPicker from '../components/dnscreds/DNSCredentialPicker.vue'
import DNSCredentialManager from '../components/dnscreds/DNSCredentialManager.vue'
import { useDNSCreds } from '../composables/useDNSCreds'
import { initialCred, suggestName, usableCreds, type CredMode, type DNSCredential } from '../dnscreds'
import type { HookTestResult } from '../hookTest'
import CopyHint from '../components/CopyHint.vue'
import AdvancedToggle from '../components/AdvancedToggle.vue'
import ListSkeleton from '../components/ListSkeleton.vue'
import { useAdvancedFields } from '../composables/useAdvancedFields'
import { asciiCopyName, createItem, uniqueName, type CopySource } from '../copyDraft'
import PageHeader from '../components/PageHeader.vue'
import ModuleBanner from '../components/ModuleBanner.vue'
import CompactToggle from '../components/CompactToggle.vue'
import EntityCard from '../components/EntityCard.vue'
import GroupedList from '../components/GroupedList.vue'
import GroupInput from '../components/GroupInput.vue'
import ListTools from '../components/ListTools.vue'
import SortCheck from '../components/SortCheck.vue'
import SortMoves from '../components/SortMoves.vue'
import { useGroupedList } from '../composables/useGroupSort'
import { useCompactView } from '../composables/useCompactView'
import Field from '../components/Field.vue'
import StatusBadge, { type StatusType } from '../components/StatusBadge.vue'
import LogCard from '../components/LogCard.vue'
import ClampText from '../components/ClampText.vue'
import MoreActions, { type MoreItem } from '../components/MoreActions.vue'
import { logAction, objectTarget, openObjectLogs } from '../objectLogs'
import { useFormLayout } from '../composables/useIsMobile'
import { useListText, splitLinesOrCommas } from '../composables/useListText'
import { usePolling } from '../composables/usePolling'
import { validateForm } from '../composables/useFormValidate'

interface ProviderMeta {
  name: string
  title: string
  idLabel?: string
  secretLabel?: string
  extra?: { key: string; label: string; placeholder?: string; options?: { value: string; label: string }[] }[]
  // docUrl 为服务商获取 API 凭据的页面
  docUrl?: string
  supportsAcme?: boolean
}

interface Cert {
  key?: string
  // name 为显示名称，可用任意文字，留空时显示文件名；remark 为写入目录与部署时的文件名
  name?: string
  remark: string
  enable: boolean
  // group 为列表中的分组名称，只影响展示，留空为未分组
  group?: string
  source: string
  acme: {
    domains: string[] | null
    email: string
    ca: string
    directoryUrl: string
    eabKid: string
    eabHmac: string
    keyType: string
    // profile 为 ACME 证书配置，空为 CA 默认；shortlived 为短期证书（IP 证书需要）
    profile: string
    challenge: string
    httpPort: number
    provider: string
    credentials: { id: string; secret: string; extra?: Record<string, string> }
    // credentialKey 引用已保存的 DNS 服务商凭据（issue #217），非空时服务商取自凭据、credentials 留空
    credentialKey?: string
    zone: string
    resolvers: string[] | null
    propagationTimeout: number
    skipPropagationCheck: boolean
    disableAuthoritativeCheck: boolean
    disableCname?: boolean
    // network 限定签发时的出站网络：空为自动，tcp4 仅 IPv4，tcp6 仅 IPv6
    network?: string
  }
  certFile: string
  keyFile: string
  // fnosDomain 为飞牛系统证书来源选中的证书域名
  fnosDomain?: string
  // URL 来源：证书与私钥下载地址、请求头（每行「名称: 值」）、下载使用的出站代理
  certUrl?: string
  keyUrl?: string
  urlHeaders?: string
  urlProxy?: string
  certPem: string
  keyPem: string
  issuerPem: string
  mapping: { enable: boolean; dir: string; script: string }
  deploys: Deploy[]
  updatedAt?: string
  // issuedProfile 为当前证书签发时的证书配置，由后端维护
  issuedProfile?: string
}

// Deploy 是证书变化后自动执行的部署目标：复制到本机目录、经 SSH 上传到远程主机，或重启本机容器
interface Deploy {
  enable: boolean
  type: 'local' | 'ssh' | 'docker' | 'storage'
  remark: string
  connection: string
  dir: string
  // certName / keyName 为自定义的证书与私钥文件名，需同时填写；留空沿用证书映射的文件名
  certName: string
  keyName: string
  command: string
  containers: string[]
  deployedHash?: string
  deployedAt?: string
}

interface DeployState {
  running: boolean
  lastError?: string
  nextRetry?: string
}

interface CertView extends Cert {
  key: string
  info?: { domains: string[]; issuer: string; notBefore: string; notAfter: string }
  state: { obtaining: boolean; lastError?: string; nextRetry?: string; mappingNote?: string; deploys?: DeployState[]; lastRun?: string }
}

// DeployTargets 对应 GET /api/ssl/deploy-targets
interface DeployTargets {
  ssh: { key: string; name: string; host: string; trusted: boolean }[]
  containers: string[]
  containersError?: string
  storages: { key: string; name: string; type: string; enable: boolean; readOnly: boolean }[]
}

const certs = ref<CertView[]>([])
const providers = ref<ProviderMeta[]>([])
const loading = ref(true)
const compact = useCompactView('ssl')
// 列表的搜索、分组与排序；顺序与分组的修改不会重新申请或部署证书
const gl = useGroupedList<CertView>({
  storageKey: 'ssl.groups',
  items: () => certs.value,
  base: '/api/ssl/certs',
  reload: load,
  matches: (c, q) => [c.name ?? '', c.remark, c.group ?? '', sourceText(c.source), ...domainsOf(c)].join('\n').toLowerCase().includes(q),
})
const editorVisible = ref(false)
const saving = ref(false)
const editing = ref<Cert>(emptyCert())
// 复制证书时的模板，普通新增与编辑时为 null
const copyFrom = ref<CopySource | null>(null)
// 查看密钥明文时取自哪个证书：复制时为模板，提交占位符即沿用模板的密钥
const secretKey = computed(() => editing.value.key || copyFrom.value?.key)
const extra = ref<Record<string, string>>({})
// 凭据来源（issue #217）：已保存的凭据或就地填写；credKey 为所选凭据，保存时写入 acme.credentialKey
const dnsCreds = useDNSCreds()
const credsVisible = ref(false)
const credMode = ref<CredMode>('inline')
const credKey = ref('')
const credMissing = ref(false)
const settingsVisible = ref(false)
interface RenewSettings {
  enable: boolean
  renewBeforeDays: number
  shortLivedRenewHours: number
  defaultEmail: string
}
const settings = ref<RenewSettings>()
// renewSettings 为当前生效的续签设置，用于显示横幅
const renewSettings = ref<RenewSettings>()
const enabling = ref(false)
const targets = ref<DeployTargets>({ ssh: [], containers: [], storages: [] })
const deploying = ref('')
const { t } = useI18n()
const route = useRoute()
const router = useRouter()
// 列表最近一次加载失败的原因，空为成功；接口出错时列表显示错误而不是空状态
const loadError = ref('')
const { isMobile, labelPosition } = useFormLayout()
// 定时刷新，标签页在后台时暂停
const polling = usePolling(load, 5000)
// 编辑弹窗的未保存保护：Esc、遮罩、关闭按钮、路由离开、刷新与搜索跳转都会先询问；只读查看不保护
// extra 是保存时写入 acme.credentials.extra 的独立缓冲，一并纳入比较
const editorGuard = useEditGuard({ visible: editorVisible, value: () => [editing.value, extra.value, credMode.value, credKey.value], disabled: () => readonly.value })
const settingsGuard = useEditGuard({ visible: settingsVisible, value: () => settings.value, disabled: () => readonly.value })
// 只读查看时编辑入口显示为「查看」
const editText = computed(() => (readonly.value ? t('viewState.view') : t('common.edit')))

const currentProvider = computed(() => providers.value.find((p) => p.name === editing.value.acme.provider))
// 输入框保留原始文本，回车、逗号可正常输入（见 useListText）
// isIPAddress 判断是否为 IP 地址（IPv6 可带方括号），域名中不会出现冒号
function isIPAddress(s: string) {
  const v = s.trim().replace(/^\[|\]$/g, '')
  return /^\d{1,3}(\.\d{1,3}){3}$/.test(v) || v.includes(':')
}
// 短期证书续签提前小时数，用于提示与状态判断
const renewHours = computed(() => renewSettings.value?.shortLivedRenewHours ?? 24)
// ipNeedsSetup 在填写了 IP 地址、但验证方式或证书配置不满足 IP 证书要求时提示一键设置
// （自建 CA 不限制 CA 与证书配置，但与后端一致仍要求 HTTP-01 验证）
const ipNeedsSetup = computed(() => {
  const a = editing.value.acme
  if (!(a.domains ?? []).some(isIPAddress)) {
    return false
  }
  if (a.ca === 'custom') {
    return a.challenge !== 'http'
  }
  return a.challenge !== 'http' || a.profile !== 'shortlived' || ['zerossl', 'google'].includes(a.ca)
})

// applyIPCert 按 IP 证书要求设置：Let's Encrypt、短期证书、HTTP-01 验证；自建 CA 只切换验证方式
function applyIPCert() {
  const a = editing.value.acme
  if (a.ca === 'custom') {
    a.challenge = 'http'
    return
  }
  if (a.ca !== 'letsencrypt-staging') {
    a.ca = 'letsencrypt'
  }
  a.profile = 'shortlived'
  a.challenge = 'http'
}

const domainsText = useListText(() => editing.value.acme.domains, (v) => (editing.value.acme.domains = v), { split: splitLinesOrCommas })
const resolversText = useListText(() => editing.value.acme.resolvers, (v) => (editing.value.acme.resolvers = v), {
  split: splitLinesOrCommas,
  separator: ', ',
})

// labelOf 返回证书的显示名：显示名称优先，其次文件名与第一个 ACME 域名，与后端 label 一致
function labelOf(c: Cert) {
  return c.name || c.remark || c.acme?.domains?.[0] || ''
}

function emptyCert(): Cert {
  return {
    name: '',
    remark: '',
    enable: true,
    source: 'acme',
    acme: {
      domains: [],
      email: '',
      ca: 'letsencrypt',
      directoryUrl: '',
      eabKid: '',
      eabHmac: '',
      keyType: 'P256',
      profile: '',
      challenge: 'dns',
      httpPort: 0,
      provider: 'alidns',
      credentials: { id: '', secret: '' },
      zone: '',
      resolvers: [],
      propagationTimeout: 300,
      skipPropagationCheck: false,
      disableAuthoritativeCheck: false,
      disableCname: false,
      network: '',
    },
    certFile: '',
    keyFile: '',
    fnosDomain: '',
    certUrl: '',
    keyUrl: '',
    urlHeaders: '',
    urlProxy: '',
    certPem: '',
    keyPem: '',
    issuerPem: '',
    mapping: { enable: false, dir: '', script: '' },
    deploys: [],
  }
}

// 编辑框的前端校验：按证书来源检查必填项
const formRef = ref<FormInstance>()
const rules = computed<FormRules>(() => ({
  'acme.domains': [{ trigger: 'blur', validator: (_r: unknown, v: string[] | undefined, cb: (e?: Error) => void) => cb((v ?? []).some((x) => x.trim()) ? undefined : new Error(t('ssl.domainsRequired'))) }],
  certPem: [{ required: true, whitespace: true, message: t('ssl.certPemRequired'), trigger: 'blur' }],
  keyPem: [{ required: true, whitespace: true, message: t('ssl.keyPemRequired'), trigger: 'blur' }],
  certFile: [{ required: true, whitespace: true, message: t('ssl.pathRequired'), trigger: 'blur' }],
  keyFile: [{ required: true, whitespace: true, message: t('ssl.pathRequired'), trigger: 'blur' }],
  fnosDomain: [{ required: true, message: t('ssl.fnosCertRequired'), trigger: 'change' }],
  certUrl: [{ required: true, whitespace: true, message: t('ssl.urlRequired'), trigger: 'blur' }],
  keyUrl: [{ required: true, whitespace: true, message: t('ssl.urlRequired'), trigger: 'blur' }],
}))

// 高级设置：ACME 的邮箱、CA、密钥类型与 DNS 检查参数与默认值不同时计数，打开编辑框时有改动则自动展开
const adv = useAdvancedFields(() => {
  const a = editing.value.acme
  const dns = a.challenge !== 'http'
  return [
    !!a.email?.trim(),
    a.ca && a.ca !== 'letsencrypt',
    a.keyType && a.keyType !== 'P256',
    !!a.profile,
    !!a.network,
    dns && !!a.zone?.trim(),
    dns && a.disableCname,
    dns && !!a.resolvers?.length,
    dns && a.propagationTimeout && a.propagationTimeout !== 300,
    dns && (a.skipPropagationCheck || a.disableAuthoritativeCheck),
  ]
})

function addDeploy() {
  editing.value.deploys.push({ enable: true, type: 'local', remark: '', connection: '', dir: '', certName: '', keyName: '', command: '', containers: [] })
}

// defaultFileName 返回未自定义文件名时使用的默认文件名（文件名中的 * 替换为 _，与后端一致）
function defaultFileName(ext: string) {
  const base = editing.value.remark.trim().replaceAll('*', '_') || t('ssl.fileName')
  return base + ext
}

// enabledDeploys 返回启用的部署目标及其下标（运行状态按下标对应）
function enabledDeploys(c: CertView) {
  return (c.deploys ?? []).map((deploy, index) => ({ deploy, index })).filter((d) => d.deploy.enable)
}

// deployTitle 返回部署目标的显示名：备注优先，否则显示主机或容器
function deployTitle(d: Deploy) {
  if (d.remark) {
    return d.remark
  }
  if (d.type === 'docker') {
    return t('ssl.deployDockerTitle', { names: (d.containers ?? []).join(', ') })
  }
  if (d.type === 'local') {
    return t('ssl.deployLocalTitle', { dir: d.dir })
  }
  if (d.type === 'storage') {
    const mount = targets.value.storages.find((o) => o.key === d.connection)?.name ?? d.connection
    return t('ssl.deployStorageTitle', { mount, dir: d.dir })
  }
  const name = targets.value.ssh.find((o) => o.key === d.connection)?.name ?? d.connection
  return `${name}:${d.dir}`
}

// deployLine 计算部署目标的状态文字与样式
function deployLine(c: CertView, i: number): { text: string; cls: string } {
  const st = c.state.deploys?.[i]
  const d = c.deploys[i]
  if (st?.running) {
    return { text: t('ssl.deployRunning'), cls: 'pending' }
  }
  if (st?.lastError) {
    const retry = st.nextRetry ? t('ssl.deployRetryAt', { time: new Date(st.nextRetry).toLocaleString() }) : ''
    return { text: t('ssl.deployFailed', { error: st.lastError }) + retry, cls: 'error' }
  }
  if (d.deployedAt) {
    return { text: t('ssl.deployedAt', { time: new Date(d.deployedAt).toLocaleString() }), cls: 'ok' }
  }
  return { text: t('ssl.deployPending'), cls: 'pending' }
}

// fnos 为飞牛系统登记的证书；available 为 false 时不显示该来源（不是飞牛系统或容器未挂载）
interface FnOSCert {
  domain: string
  san?: string[]
  notAfter?: string
  used?: boolean
}
const fnos = ref<{ available: boolean; certs: FnOSCert[]; error?: string }>({ available: false, certs: [] })
// fnosOptions 保留已选但已从飞牛中删除的证书，避免下拉框显示为空
const fnosOptions = computed(() => {
  const list = fnos.value.certs
  const cur = editing.value.fnosDomain
  if (cur && !list.some((c) => c.domain.toLowerCase() === cur.toLowerCase())) {
    return [{ domain: cur }, ...list]
  }
  return list
})

async function loadFnOS() {
  try {
    fnos.value = await api.get<{ available: boolean; certs: FnOSCert[]; error?: string }>('/api/ssl/fnos-certs')
  } catch {
    fnos.value = { available: false, certs: [] }
  }
}

async function loadTargets() {
  try {
    targets.value = await api.get<DeployTargets>('/api/ssl/deploy-targets')
  } catch {
    targets.value = { ssh: [], containers: [], storages: [] }
  }
}

// deployNow 立即部署到全部启用的目标，逐个提示结果
async function deployNow(c: CertView) {
  deploying.value = c.key
  try {
    const res = await api.post<{ index: number; name: string; ok: boolean; error?: string }[]>(`/api/ssl/certs/${c.key}/deploy`)
    const failed = res.filter((r) => !r.ok)
    if (failed.length) {
      ElMessage.error(failed.map((r) => `${r.name}: ${r.error}`).join('\n'))
    } else {
      ElMessage.success(t('ssl.deployDone', { count: res.length }))
    }
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    deploying.value = ''
    await load()
  }
}

function sourceText(s: string) {
  return ({ acme: 'ACME', upload: t('ssl.sourceUploadShort'), file: t('ssl.sourceFileShort'), fnos: t('ssl.sourceFnosShort'), url: t('ssl.sourceUrlShort') } as Record<string, string>)[s] ?? s
}

// isShortLived 判断是否为短期证书：配置为短期证书，或已签发证书总有效期不足 10 天（与后端一致）
function isShortLived(c: CertView) {
  if (c.source === 'acme' && c.acme.profile === 'shortlived') {
    return true
  }
  return !!c.info && new Date(c.info.notAfter).getTime() - new Date(c.info.notBefore).getTime() < 10 * 86400000
}

// validUntil 显示到期时间，短期证书精确到时分
function validUntil(c: CertView) {
  if (!c.info) {
    return '-'
  }
  const d = new Date(c.info.notAfter)
  return isShortLived(c) ? d.toLocaleString() : d.toLocaleDateString()
}

function domainsOf(c: CertView) {
  return c.info?.domains ?? c.acme.domains ?? []
}

// certStatus 计算证书展示状态：停用的证书只显示“已停用”
function certStatus(c: CertView): { type: StatusType; text: string; title?: string } {
  if (!c.enable) {
    return { type: 'off', text: t('ssl.deactivated') }
  }
  if (c.state.obtaining) {
    return { type: 'pending', text: t('ssl.issuing') }
  }
  if (c.info) {
    const left = new Date(c.info.notAfter).getTime() - Date.now()
    const d = Math.floor(left / 86400000)
    if (left < 0) {
      return { type: 'error', text: t('ssl.expired') }
    }
    if (isShortLived(c)) {
      // 短期证书剩余不足 2 天时按小时显示；剩余不到续签提前量的一半说明续签未成功
      const h = Math.floor(left / 3600000)
      const text = d < 2 ? t('ssl.hoursLeft', { hours: h }) : t('ssl.daysLeft', { days: d })
      if (c.state.lastError) {
        return { type: 'warn', text: `${text} · ${t('ssl.renewFailedShort')}`, title: c.state.lastError }
      }
      return { type: h < renewHours.value / 2 ? 'warn' : 'ok', text }
    }
    if (c.state.lastError) {
      return { type: 'warn', text: t('ssl.daysLeftRenewFailed', { days: d }), title: c.state.lastError }
    }
    return { type: d < 15 ? 'warn' : 'ok', text: t('ssl.daysLeft', { days: d }) }
  }
  if (c.state.lastError) {
    return { type: 'error', text: t('ssl.issueFailed'), title: c.state.lastError }
  }
  return { type: 'pending', text: c.source === 'acme' ? t('ssl.pendingIssue') : t('ssl.notLoaded') }
}

async function load() {
  try {
    certs.value = await api.get<CertView[]>('/api/ssl/certs')
    loadError.value = ''
  } catch (e) {
    loadError.value = errorText(e)
  } finally {
    loading.value = false
  }
}

// openEditor 打开编辑框：copy 为 true 时以 row 为模板新建副本
function openEditor(row?: CertView, copy = false) {
  copyFrom.value = null
  if (row) {
    const { info: _i, state: _s, ...cert } = row
    editing.value = JSON.parse(JSON.stringify(cert))
    // 旧配置没有验证方式字段，视为 DNS 验证
    editing.value.acme.challenge ||= 'dns'
    editing.value.acme.profile ??= ''
    // 没有显示名称时后端省略该字段
    editing.value.name ??= ''
    // 自动网络在后端省略该字段，补成空串让下拉框选中「自动」
    editing.value.acme.network ??= ''
    editing.value.deploys = (editing.value.deploys ?? []).map((d) => ({ ...d, certName: d.certName ?? '', keyName: d.keyName ?? '', containers: d.containers ?? [] }))
    if (copy) {
      copyFrom.value = { key: row.key, name: row.name || row.remark || domainsOf(row)[0] || '' }
      editing.value.key = ''
      editing.value.name = uniqueName(row.name, certs.value.map((x) => x.name))
      // remark 用作映射文件名，只能是 ASCII 字符；没有填写时留空
      editing.value.remark = uniqueName(row.remark, certs.value.map((x) => x.remark), asciiCopyName)
      // 签发记录与部署记录属于模板，副本重新签发、重新部署（上传的证书内容是配置本身，予以保留）
      editing.value.updatedAt = undefined
      editing.value.issuedProfile = undefined
      // 部署目标可能写到与模板相同的远程文件，先停用，确认文件名不冲突后再启用
      editing.value.deploys = editing.value.deploys.map(({ deployedHash: _h, deployedAt: _a, ...d }) => ({ ...d, enable: false }))
      if (editing.value.source !== 'upload') {
        editing.value.certPem = ''
        editing.value.keyPem = ''
        editing.value.issuerPem = ''
      }
    }
  } else {
    editing.value = emptyCert()
  }
  loadTargets()
  loadFnOS()
  extra.value = { ...(editing.value.acme.credentials.extra ?? {}) }
  const cred = initialCred(editing.value.acme.credentialKey, !row, usableCreds(dnsCreds.list.value, providers.value, true))
  credMode.value = cred.mode
  credKey.value = cred.key
  credMissing.value = false
  onCredSelect(credMode.value === 'saved' ? dnsCreds.find(credKey.value) : undefined)
  adv.reset()
  editorVisible.value = true
  void nextTick(() => formRef.value?.clearValidate())
}

function readFile(e: Event, field: 'certPem' | 'keyPem') {
  const f = (e.target as HTMLInputElement).files?.[0]
  if (f) {
    f.text().then((text) => (editing.value[field] = text))
  }
}

// testScript 按证书文件更新后相同的变量执行一次对话框中（可以尚未保存的）证书变化脚本
function testScript() {
  return api.post<HookTestResult>('/api/ssl/test-script', { remark: editing.value.remark, mapping: editing.value.mapping })
}

// onCredSelect 选中已保存的凭据后表单改用它的服务商
function onCredSelect(c: DNSCredential | undefined) {
  if (c) {
    editing.value.acme.provider = c.provider
    credMissing.value = false
  }
}

// saveCredAs 返回把当前就地填写的凭据存为常用凭据的预填内容；已保存的密钥先取回明文
async function saveCredAs(): Promise<Partial<DNSCredential> | null> {
  const acme = editing.value.acme
  let secret = acme.credentials.secret
  if (secret === SECRET_MASK && secretKey.value) {
    secret = (await fetchSecret(`/api/ssl/certs/${secretKey.value}/secrets`, 'secret')) ?? ''
  }
  const title = currentProvider.value?.title ?? acme.provider
  return {
    name: suggestName(title, dnsCreds.list.value.map((c) => c.name)),
    provider: acme.provider,
    credentials: { id: acme.credentials.id, secret, extra: { ...extra.value } },
  }
}

async function save() {
  // 必填项先在前端检查，未填时标红并聚焦
  if (!(await validateForm(formRef.value, adv.reveal))) {
    return
  }
  const dnsSaved = editing.value.source === 'acme' && editing.value.acme.challenge !== 'http' && credMode.value === 'saved'
  if (dnsSaved && !credKey.value) {
    credMissing.value = true
    return
  }
  saving.value = true
  try {
    // 在副本上写凭据来源，保存失败时表单里就地填写的内容不受影响
    const { key, ...body } = JSON.parse(JSON.stringify(editing.value)) as Cert
    if (dnsSaved) {
      body.acme.credentialKey = credKey.value
      body.acme.credentials = { id: '', secret: '' }
    } else {
      body.acme.credentialKey = ''
      body.acme.credentials.extra = { ...extra.value }
    }
    if (key) {
      await api.put(`/api/ssl/certs/${key}`, body)
    } else {
      await createItem('/api/ssl/certs', body, copyFrom.value)
    }
    editorVisible.value = false
    ElMessage.success(body.source === 'acme' ? t('ssl.savedAcme') : t('common.saved'))
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    saving.value = false
  }
}

async function toggle(row: CertView, enable: boolean) {
  if (!enable && !(await confirmImpact({ kind: 'cert', key: row.key, name: labelOf(row) || row.key, action: 'disable' }))) {
    return
  }
  try {
    await api.put(`/api/ssl/certs/${row.key}/enable`, { enable })
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

// logTarget 返回证书的对象日志目标；日志来源名称与后端一致：显示名称 > 文件名 > 首个 ACME 域名 > key
function logTarget(c: CertView) {
  return objectTarget('ssl', { key: c.key, name: labelOf(c) || c.key || '' })
}

// openRun 本轮签发：签发、保存与随后各部署目标的日志带同一个执行 ID，按阶段与结果标注，区分签发成功与部署失败。
// 执行 ID 优先取运行状态；服务重启后状态里没有，就从日志里找这张证书最近一次签发的记录
async function openRun(c: CertView) {
  const base = logTarget(c)
  let rid = c.state.lastRun ?? ''
  if (!rid) {
    try {
      const q = new URLSearchParams({ limit: '1', objKey: base.scope.objKey ?? '', objName: base.scope.objName ?? '' })
      q.append('field', 'stage:issue')
      q.append('field', 'rid')
      const list = await api.get<{ fields?: Record<string, string> }[] | null>(`/api/ssl/logs?${q.toString()}`)
      rid = list?.[0]?.fields?.rid ?? ''
    } catch (e) {
      ElMessage.error(errorText(e))
      return
    }
  }
  if (!rid) {
    ElMessage.info(t('logx.ssl.noRun'))
    return
  }
  openObjectLogs({ ...base, title: t('logx.ssl.runTitle', { name: base.title }), scope: { ...base.scope, rid }, nameMatched: false, note: t('logx.ssl.runNote') })
}

// 手机端卡片「更多」菜单里的次要操作，行为与桌面端按钮一致；只读账号保留下载类与日志
function moreItems(c: CertView): MoreItem[] {
  const items: MoreItem[] = []
  if (!readonly.value && c.info && enabledDeploys(c).length) {
    items.push({ key: 'deploy', label: t('ssl.deployNow'), icon: Send, disabled: !c.enable || deploying.value === c.key, run: () => deployNow(c) })
  }
  if (c.info) {
    items.push({ key: 'dl-crt', label: t('ssl.dlCrt'), icon: Download, run: () => download(c, 'crt') })
    items.push({ key: 'dl-key', label: t('ssl.dlKey'), icon: Download, run: () => download(c, 'key') })
    items.push({ key: 'dl-issuer', label: t('ssl.dlIssuer'), icon: Download, disabled: !c.issuerPem, run: () => download(c, 'issuer') })
  }
  items.push(logAction(() => logTarget(c)))
  if (c.source === 'acme') {
    items.push({ key: 'lastRun', label: t('logx.ssl.lastRun'), icon: ListChecks, run: () => void openRun(c) })
  }
  if (readonly.value) {
    return items
  }
  items.push({ key: 'dup', label: t('common.duplicate'), icon: CopyPlus, run: () => openEditor(c, true) })
  items.push({ key: 'del', label: t('common.delete'), icon: Trash2, danger: true, confirm: t('ssl.confirmDelete'), run: () => remove(c) })
  return items
}

async function renew(row: CertView) {
  try {
    await api.post(`/api/ssl/certs/${row.key}/renew`)
    ElMessage.success(t('ssl.renewStarted'))
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

function download(row: CertView, type: string) {
  window.open(`/api/ssl/certs/${row.key}/download?type=${type}`, '_blank')
}

async function remove(row: CertView) {
  if (!(await confirmImpact({ kind: 'cert', key: row.key, name: labelOf(row) || row.key, action: 'delete', message: t('ssl.confirmDelete') }))) {
    return
  }
  try {
    await api.del(`/api/ssl/certs/${row.key}`)
    await load()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

async function loadRenew() {
  renewSettings.value = await api.get<RenewSettings>('/api/ssl/settings')
}

async function openSettings() {
  await loadRenew()
  settings.value = JSON.parse(JSON.stringify(renewSettings.value))
  settingsVisible.value = true
}

async function enableRenew() {
  if (!renewSettings.value) {
    return
  }
  enabling.value = true
  try {
    await api.put('/api/ssl/settings', { ...renewSettings.value, enable: true })
    ElMessage.success(t('ssl.renewEnabled'))
    await loadRenew()
  } catch (e) {
    ElMessage.error((e as Error).message)
  } finally {
    enabling.value = false
  }
}

async function saveSettings() {
  try {
    await api.put('/api/ssl/settings', settings.value)
    settingsVisible.value = false
    ElMessage.success(t('common.saved'))
    await loadRenew()
  } catch (e) {
    ElMessage.error((e as Error).message)
  }
}

onMounted(async () => {
  loadRenew()
  loadTargets()
  loadFnOS()
  try {
    providers.value = await api.get<ProviderMeta[]>('/api/ssl/providers')
    void dnsCreds.load()
  } catch {
    // 服务商列表读取失败不阻止证书列表加载；列表本身失败时显示错误
  }
  await load()
  openFromQuery()
  polling.start()
})

// openFromQuery 处理从其他页面带来的参数：?add=域名1,域名2 打开新增证书表单并预填域名（如 Web 服务里缺证书的站点），
// ?q=关键字 筛选证书列表。处理后去掉参数，刷新页面不会重复打开
function openFromQuery() {
  const add = route.query.add
  const q = route.query.q
  if (typeof add !== 'string' && typeof q !== 'string') {
    return
  }
  if (typeof q === 'string' && q) {
    gl.filterText.value = q
  }
  if (typeof add === 'string') {
    openEditor()
    editing.value.acme.domains = add
      .split(',')
      .map((d) => d.trim())
      .filter(Boolean)
  }
  void router.replace({ query: {} })
}

// 已在证书页时再从其他入口带参数跳来，组件不会重新挂载，需要监听参数变化
watch(
  () => [route.query.add, route.query.q],
  () => openFromQuery(),
)
</script>

<style scoped>
.one-line {
  display: block;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
/* 桌面卡片视图：域名字段占多列而不是整行，与有效期、颁发者、更新时间同排 */
@media (min-width: 768px) {
  .entity-body .ssl-domain.field.wide {
    grid-column: span 2;
  }
}
@media (min-width: 1100px) {
  .entity-body .ssl-domain.field.wide {
    grid-column: span 3;
  }
}
.cred-link {
  margin-left: var(--g-space-5);
}
.http-tip {
  margin-bottom: var(--g-space-5);
}
.err-line {
  font-size: var(--g-fs-sm);
  color: var(--el-color-danger);
  word-break: break-all;
}
.copy-reissue {
  margin-bottom: var(--g-space-6);
}
.w-260 {
  width: 260px;
}
.w-160 {
  width: 160px;
}
.fnos-opt-note {
  float: right;
  margin-left: var(--g-space-6);
  color: var(--el-text-color-secondary);
  font-size: var(--g-fs-sm);
}
.file-pick {
  display: inline-flex;
  align-items: center;
  gap: var(--g-space-1);
  margin-top: var(--g-space-2);
  font-size: var(--g-fs-sm);
  color: var(--g-text-primary);
  cursor: pointer;
}
.file-pick input {
  display: none;
}
.deploy-help {
  margin: calc(-1 * var(--g-space-2)) 0 var(--g-space-5);
}
.deploy-box {
  border: 1px solid var(--g-border);
  border-radius: var(--g-radius-sm);
  padding: var(--g-space-4) var(--g-space-4) 0;
  margin-bottom: var(--g-space-4);
}
.deploy-head {
  display: flex;
  flex-wrap: wrap;
  gap: var(--g-space-3) var(--g-space-4);
  align-items: center;
  margin-bottom: var(--g-space-5);
}
.deploy-names {
  display: flex;
  gap: var(--g-space-3);
  width: 100%;
}
.deploy-remark {
  width: 200px;
}
.full {
  width: 100%;
}
.opt-meta {
  margin-left: var(--g-space-3);
  font-size: var(--g-fs-sm);
  color: var(--el-text-color-secondary);
}
.opt-warn {
  margin-left: var(--g-space-3);
  font-size: var(--g-fs-sm);
  color: var(--el-color-warning);
}
.form-help.warn {
  color: var(--el-color-warning);
}

.deploy-line {
  display: flex;
  align-items: center;
  gap: var(--g-space-2);
  flex-wrap: wrap;
  font-size: var(--g-fs-sm);
}
.deploy-line .dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--el-text-color-placeholder);
}
.deploy-line.ok .dot {
  background: var(--el-color-success);
}
.deploy-line.error .dot {
  background: var(--el-color-danger);
}
.deploy-line.error .meta {
  color: var(--el-color-danger);
  word-break: break-all;
}
.deploy-line.pending .dot {
  background: var(--el-color-warning);
}
.el-checkbox {
  white-space: normal;
  height: auto;
  min-height: 32px;
}
@media (max-width: 767.98px) {
  .w-260,
  .w-160 {
    width: 100%;
  }
  .deploy-remark {
    width: auto;
    flex: 1;
    min-width: 120px;
  }
}
</style>
