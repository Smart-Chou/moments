<template>
  <div class="p-4 space-y-4">
    <AdminHeader title="设置" />

    <section class="space-y-1.5">
      <h2 class="px-1 text-xs text-gray-400 dark:text-gray-500">基本设置</h2>
      <div class="bg-gray-50 dark:bg-gray-800 rounded-xl shadow-sm overflow-hidden divide-y divide-gray-100 dark:divide-gray-700">
        <div>
          <div class="px-4 py-3 flex items-center justify-between gap-3 cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors" @click="toggle('title')">
            <span class="text-sm text-gray-700 dark:text-gray-300 shrink-0">网站标题</span>
            <div class="flex items-center gap-1 min-w-0">
              <span class="text-sm text-gray-400 dark:text-gray-500 truncate">{{ state.title || '未设置' }}</span>
              <UIcon name="i-heroicons-chevron-right" :class="['w-4 h-4 text-gray-300 dark:text-gray-600 shrink-0 transition-transform', openKey === 'title' ? 'rotate-90' : '']" />
            </div>
          </div>
          <div v-show="openKey === 'title'" class="px-4 py-3 bg-gray-50 dark:bg-gray-700/30 border-t border-gray-100 dark:border-gray-600">
            <UInput v-model="state.title" placeholder="输入网站标题" class="w-full" />
          </div>
        </div>

        <div>
          <div class="px-4 py-3 flex items-center justify-between gap-3 cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors" @click="toggle('beiAnNo')">
            <span class="text-sm text-gray-700 dark:text-gray-300 shrink-0">备案号</span>
            <div class="flex items-center gap-1 min-w-0">
              <span class="text-sm text-gray-400 dark:text-gray-500 truncate">{{ state.beiAnNo || '未设置' }}</span>
              <UIcon name="i-heroicons-chevron-right" :class="['w-4 h-4 text-gray-300 dark:text-gray-600 shrink-0 transition-transform', openKey === 'beiAnNo' ? 'rotate-90' : '']" />
            </div>
          </div>
          <div v-show="openKey === 'beiAnNo'" class="px-4 py-3 bg-gray-50 dark:bg-gray-700/30 border-t border-gray-100 dark:border-gray-600">
            <UInput v-model="state.beiAnNo" placeholder="没有可以不填写" class="w-full" />
          </div>
        </div>

        <div>
          <div class="px-4 py-3 flex items-center justify-between gap-3 cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors" @click="toggle('adminUserName')">
            <span class="text-sm text-gray-700 dark:text-gray-300 shrink-0">管理账号</span>
            <div class="flex items-center gap-1 min-w-0">
              <span class="text-sm text-gray-400 dark:text-gray-500 truncate">{{ state.adminUserName || '未设置' }}</span>
              <UIcon name="i-heroicons-chevron-right" :class="['w-4 h-4 text-gray-300 dark:text-gray-600 shrink-0 transition-transform', openKey === 'adminUserName' ? 'rotate-90' : '']" />
            </div>
          </div>
          <div v-show="openKey === 'adminUserName'" class="px-4 py-3 bg-gray-50 dark:bg-gray-700/30 border-t border-gray-100 dark:border-gray-600">
            <UInput v-model="state.adminUserName" class="w-full" />
          </div>
        </div>

        <div>
          <div class="px-4 py-3 flex items-center justify-between gap-3 cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors" @click="toggle('favicon')">
            <span class="text-sm text-gray-700 dark:text-gray-300 shrink-0">Favicon</span>
            <div class="flex items-center gap-1.5 min-w-0">
              <UAvatar :src="state.favicon" size="2xs" />
              <UIcon name="i-heroicons-chevron-right" :class="['w-4 h-4 text-gray-300 dark:text-gray-600 shrink-0 transition-transform', openKey === 'favicon' ? 'rotate-90' : '']" />
            </div>
          </div>
          <div v-show="openKey === 'favicon'" class="px-4 py-3 bg-gray-50 dark:bg-gray-700/30 border-t border-gray-100 dark:border-gray-600 space-y-2">
            <UInput v-model="state.favicon" placeholder="输入图标地址或上传" class="w-full" />
            <label class="cursor-pointer inline-block">
              <UInput type="file" @change="uploadFavicon" accept="image/*" class="hidden" />
              <UButton size="xs" color="gray" icon="i-carbon-upload" class="rounded-full">上传图标</UButton>
            </label>
          </div>
        </div>
      </div>
    </section>

    <section class="space-y-1.5">
      <h2 class="px-1 text-xs text-gray-400 dark:text-gray-500">内容设置</h2>
      <div class="bg-gray-50 dark:bg-gray-800 rounded-xl shadow-sm overflow-hidden divide-y divide-gray-100 dark:divide-gray-700">
        <div>
          <div class="px-4 py-3 flex items-center justify-between gap-3 cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors" @click="toggle('feedMaxItems')">
            <span class="text-sm text-gray-700 dark:text-gray-300 shrink-0">Feed 最大条数</span>
            <div class="flex items-center gap-1 min-w-0">
              <span class="text-sm text-gray-400 dark:text-gray-500 truncate">{{ state.feedMaxItems ?? '默认' }}</span>
              <UIcon name="i-heroicons-chevron-right" :class="['w-4 h-4 text-gray-300 dark:text-gray-600 shrink-0 transition-transform', openKey === 'feedMaxItems' ? 'rotate-90' : '']" />
            </div>
          </div>
          <div v-show="openKey === 'feedMaxItems'" class="px-4 py-3 bg-gray-50 dark:bg-gray-700/30 border-t border-gray-100 dark:border-gray-600">
            <UInput v-model.number="state.feedMaxItems" type="number" placeholder="留空则默认（15 条）" class="w-full" />
          </div>
        </div>

        <div>
          <div class="px-4 py-3 flex items-center justify-between gap-3 cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors" @click="toggle('maxCommentLength')">
            <span class="text-sm text-gray-700 dark:text-gray-300 shrink-0">评论最大字数</span>
            <div class="flex items-center gap-1 min-w-0">
              <span class="text-sm text-gray-400 dark:text-gray-500 truncate">{{ state.maxCommentLength }}</span>
              <UIcon name="i-heroicons-chevron-right" :class="['w-4 h-4 text-gray-300 dark:text-gray-600 shrink-0 transition-transform', openKey === 'maxCommentLength' ? 'rotate-90' : '']" />
            </div>
          </div>
          <div v-show="openKey === 'maxCommentLength'" class="px-4 py-3 bg-gray-50 dark:bg-gray-700/30 border-t border-gray-100 dark:border-gray-600">
            <UInput v-model.number="state.maxCommentLength" type="number" class="w-full" />
          </div>
        </div>

        <div>
          <div class="px-4 py-3 flex items-center justify-between gap-3 cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors" @click="toggle('memoMaxLength')">
            <span class="text-sm text-gray-700 dark:text-gray-300 shrink-0">发言最大字符数</span>
            <div class="flex items-center gap-1 min-w-0">
              <span class="text-sm text-gray-400 dark:text-gray-500 truncate">{{ state.memoMaxLength > 0 ? state.memoMaxLength : '不限制' }}</span>
              <UIcon name="i-heroicons-chevron-right" :class="['w-4 h-4 text-gray-300 dark:text-gray-600 shrink-0 transition-transform', openKey === 'memoMaxLength' ? 'rotate-90' : '']" />
            </div>
          </div>
          <div v-show="openKey === 'memoMaxLength'" class="px-4 py-3 bg-gray-50 dark:bg-gray-700/30 border-t border-gray-100 dark:border-gray-600">
            <UInput v-model.number="state.memoMaxLength" type="number" placeholder="0 表示不限制" class="w-full" />
          </div>
        </div>

        <div>
          <div class="px-4 py-3 flex items-center justify-between gap-3 cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors" @click="toggle('commentOrder')">
            <span class="text-sm text-gray-700 dark:text-gray-300 shrink-0">评论排序</span>
            <div class="flex items-center gap-1 min-w-0">
              <span class="text-sm text-gray-400 dark:text-gray-500 truncate">{{ state.commentOrder === 'asc' ? '正序' : '倒序' }}</span>
              <UIcon name="i-heroicons-chevron-right" :class="['w-4 h-4 text-gray-300 dark:text-gray-600 shrink-0 transition-transform', openKey === 'commentOrder' ? 'rotate-90' : '']" />
            </div>
          </div>
          <div v-show="openKey === 'commentOrder'" class="px-4 py-3 bg-gray-50 dark:bg-gray-700/30 border-t border-gray-100 dark:border-gray-600">
            <USelectMenu
              v-model="state.commentOrder"
              :options="[
                {label:'倒序，越晚发布越靠前',value:'desc'},
                {label:'正序，越早发布越靠前',value:'asc'}
              ]"
              value-attribute="value"
              option-attribute="label"
              class="w-full"
            />
          </div>
        </div>

        <div>
          <div class="px-4 py-3 flex items-center justify-between gap-3 cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors" @click="toggle('timeFormat')">
            <span class="text-sm text-gray-700 dark:text-gray-300 shrink-0">日期格式</span>
            <div class="flex items-center gap-1 min-w-0">
              <span class="text-sm text-gray-400 dark:text-gray-500 truncate">{{ state.timeFormat === 'time' ? '绝对时间' : '相对时间' }}</span>
              <UIcon name="i-heroicons-chevron-right" :class="['w-4 h-4 text-gray-300 dark:text-gray-600 shrink-0 transition-transform', openKey === 'timeFormat' ? 'rotate-90' : '']" />
            </div>
          </div>
          <div v-show="openKey === 'timeFormat'" class="px-4 py-3 bg-gray-50 dark:bg-gray-700/30 border-t border-gray-100 dark:border-gray-600">
            <USelectMenu
              v-model="state.timeFormat"
              :options="[
                {label:'几分钟前（相对时间）',value:'timeAgo'},
                {label:$dayjs().format('YYYY-MM-DD HH:mm'),value:'time'}
              ]"
              value-attribute="value"
              option-attribute="label"
              class="w-full"
            />
          </div>
        </div>
      </div>
    </section>

    <section class="space-y-1.5">
      <h2 class="px-1 text-xs text-gray-400 dark:text-gray-500">功能开关</h2>
      <div class="bg-gray-50 dark:bg-gray-800 rounded-xl shadow-sm overflow-hidden divide-y divide-gray-100 dark:divide-gray-700">
        <div class="px-4 py-3 flex items-center justify-between gap-3 hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors">
          <span class="text-sm text-gray-700 dark:text-gray-300 min-w-0">自动加载内容</span>
          <UToggle v-model="state.enableAutoLoadNextPage" color="primary" class="shrink-0" />
        </div>
        <div class="px-4 py-3 flex items-center justify-between gap-3 hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors">
          <span class="text-sm text-gray-700 dark:text-gray-300 min-w-0">新布局模式</span>
          <UToggle v-model="state.enableNewMemo" color="primary" class="shrink-0" />
        </div>
        <div class="px-4 py-3 flex items-center justify-between gap-3 hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors">
          <span class="text-sm text-gray-700 dark:text-gray-300 min-w-0">评论功能</span>
          <UToggle v-model="state.enableComment" color="primary" class="shrink-0" />
        </div>
        <div class="px-4 py-3 flex items-center justify-between gap-3 hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors">
          <span class="text-sm text-gray-700 dark:text-gray-300 min-w-0">开放注册</span>
          <UToggle v-model="state.enableRegister" color="primary" class="shrink-0" />
        </div>
        <div class="px-4 py-3 flex items-center justify-between gap-3 hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors">
          <span class="text-sm text-gray-700 dark:text-gray-300 min-w-0">全局音乐播放</span>
          <UToggle v-model="state.enableMusicPlayer" color="primary" class="shrink-0" />
        </div>
        <div v-if="state.enableRegister && (!state.enableEmail || !state.smtpHost || !state.smtpUsername)" class="px-4 py-2.5 bg-orange-50/70 dark:bg-orange-500/10 border-t border-orange-100 dark:border-orange-500/20 flex items-start gap-2">
          <UIcon name="i-heroicons-exclamation-triangle" class="w-4 h-4 mt-0.5 shrink-0 text-orange-500" />
          <span class="text-xs text-orange-600 dark:text-orange-400 leading-5">注册需邮箱验证码，请先在「通知设置」中开启邮件通知并配置 SMTP，否则新用户无法注册</span>
        </div>
      </div>
    </section>

    <section class="space-y-1.5">
      <h2 class="px-1 text-xs text-gray-400 dark:text-gray-500">自定义代码</h2>
      <div class="bg-gray-50 dark:bg-gray-800 rounded-xl shadow-sm overflow-hidden divide-y divide-gray-100 dark:divide-gray-700">
        <div>
          <div class="px-4 py-3 flex items-center justify-between gap-3 cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors" @click="toggle('css')">
            <span class="text-sm text-gray-700 dark:text-gray-300 shrink-0">自定义 CSS</span>
            <div class="flex items-center gap-1 min-w-0">
              <span class="text-sm text-gray-400 dark:text-gray-500 truncate">{{ state.css ? '已设置' : '未设置' }}</span>
              <UIcon name="i-heroicons-chevron-right" :class="['w-4 h-4 text-gray-300 dark:text-gray-600 shrink-0 transition-transform', openKey === 'css' ? 'rotate-90' : '']" />
            </div>
          </div>
          <div v-show="openKey === 'css'" class="px-4 py-3 bg-gray-50 dark:bg-gray-700/30 border-t border-gray-100 dark:border-gray-600">
            <UTextarea v-model="state.css" :rows="5" placeholder="/* 输入自定义 CSS，注入到页面 head */" class="w-full font-mono text-sm" />
          </div>
        </div>

        <div>
          <div class="px-4 py-3 flex items-center justify-between gap-3 cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors" @click="toggle('js')">
            <span class="text-sm text-gray-700 dark:text-gray-300 shrink-0">自定义 JS</span>
            <div class="flex items-center gap-1 min-w-0">
              <span class="text-sm text-gray-400 dark:text-gray-500 truncate">{{ state.js ? '已设置' : '未设置' }}</span>
              <UIcon name="i-heroicons-chevron-right" :class="['w-4 h-4 text-gray-300 dark:text-gray-600 shrink-0 transition-transform', openKey === 'js' ? 'rotate-90' : '']" />
            </div>
          </div>
          <div v-show="openKey === 'js'" class="px-4 py-3 bg-gray-50 dark:bg-gray-700/30 border-t border-gray-100 dark:border-gray-600">
            <UTextarea v-model="state.js" :rows="5" placeholder="// 输入自定义 JS，页面加载时执行" class="w-full font-mono text-sm" />
          </div>
        </div>
      </div>
    </section>

    <section class="space-y-1.5">
      <h2 class="px-1 text-xs text-gray-400 dark:text-gray-500">安全设置</h2>
      <div class="bg-gray-50 dark:bg-gray-800 rounded-xl shadow-sm overflow-hidden divide-y divide-gray-100 dark:divide-gray-700">
        <div class="px-4 py-3 flex items-center justify-between gap-3 hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors">
          <span class="text-sm text-gray-700 dark:text-gray-300 min-w-0">Google Recaptcha</span>
          <UToggle v-model="state.enableGoogleRecaptcha" color="primary" class="shrink-0" />
        </div>
        <div v-if="state.enableGoogleRecaptcha" class="px-4 py-3 bg-gray-50 dark:bg-gray-700/30 border-t border-gray-100 dark:border-gray-600 space-y-3">
          <div>
            <label class="block text-xs text-gray-400 dark:text-gray-500 mb-1">Site Key</label>
            <UInput v-model="state.googleSiteKey" class="w-full" />
          </div>
          <div>
            <label class="block text-xs text-gray-400 dark:text-gray-500 mb-1">Secret Key</label>
            <UInput v-model="state.googleSecretKey" type="password" class="w-full" />
          </div>
        </div>
      </div>
    </section>

    <section class="space-y-1.5">
      <h2 class="px-1 text-xs text-gray-400 dark:text-gray-500">S3 存储配置</h2>
      <div class="bg-gray-50 dark:bg-gray-800 rounded-xl shadow-sm overflow-hidden divide-y divide-gray-100 dark:divide-gray-700">
        <div class="px-4 py-3 flex items-center justify-between gap-3 hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors">
          <span class="text-sm text-gray-700 dark:text-gray-300 min-w-0">启用 S3 存储</span>
          <UToggle v-model="state.enableS3" color="primary" class="shrink-0" />
        </div>
        <div v-if="state.enableS3" class="px-4 py-3 bg-gray-50 dark:bg-gray-700/30 border-t border-gray-100 dark:border-gray-600 space-y-3">
          <div>
            <label class="block text-xs text-gray-400 dark:text-gray-500 mb-1">Bucket 域名</label>
            <UInput v-model="state.s3.domain" placeholder="https://bucket.oss-cn-hangzhou.aliyuncs.com" class="w-full" />
          </div>
          <div>
            <label class="block text-xs text-gray-400 dark:text-gray-500 mb-1">Endpoint 地址</label>
            <UInput v-model="state.s3.endpoint" placeholder="https://oss-cn-hangzhou.aliyuncs.com" class="w-full" />
          </div>
          <div>
            <label class="block text-xs text-gray-400 dark:text-gray-500 mb-1">Bucket 名称</label>
            <UInput v-model="state.s3.bucket" placeholder="my-bucket" class="w-full" />
          </div>
          <div>
            <label class="block text-xs text-gray-400 dark:text-gray-500 mb-1">Bucket 地区</label>
            <UInput v-model="state.s3.region" placeholder="oss-cn-hangzhou" class="w-full" />
          </div>
          <div>
            <label class="block text-xs text-gray-400 dark:text-gray-500 mb-1">AccessKey</label>
            <UInput v-model="state.s3.accessKey" class="w-full" />
          </div>
          <div>
            <label class="block text-xs text-gray-400 dark:text-gray-500 mb-1">SecretKey</label>
            <UInput v-model="state.s3.secretKey" type="password" class="w-full" />
          </div>
          <div>
            <label class="block text-xs text-gray-400 dark:text-gray-500 mb-1">图片缩略图后缀</label>
            <UInput v-model="state.s3.thumbnailSuffix" placeholder="?x-oss-process=image/resize,w_200" class="w-full" />
          </div>
        </div>
      </div>
    </section>

    <section class="space-y-1.5">
      <h2 class="px-1 text-xs text-gray-400 dark:text-gray-500">通知设置</h2>
      <div class="bg-gray-50 dark:bg-gray-800 rounded-xl shadow-sm overflow-hidden divide-y divide-gray-100 dark:divide-gray-700">
        <div class="px-4 py-3 flex items-center justify-between gap-3 hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors">
          <span class="text-sm text-gray-700 dark:text-gray-300 min-w-0">邮件通知</span>
          <UToggle v-model="state.enableEmail" color="primary" class="shrink-0" />
        </div>
        <div v-if="state.enableEmail" class="px-4 py-3 bg-gray-50 dark:bg-gray-700/30 border-t border-gray-100 dark:border-gray-600 space-y-3">
          <div>
            <label class="block text-xs text-gray-400 dark:text-gray-500 mb-1">SMTP 服务器</label>
            <UInput v-model="state.smtpHost" placeholder="smtp.qq.com" class="w-full" />
          </div>
          <div>
            <label class="block text-xs text-gray-400 dark:text-gray-500 mb-1">端口</label>
            <UInput v-model="state.smtpPort" placeholder="465" class="w-full" />
          </div>
          <div>
            <label class="block text-xs text-gray-400 dark:text-gray-500 mb-1">用户名</label>
            <UInput v-model="state.smtpUsername" placeholder="email@example.com" class="w-full" />
          </div>
          <div>
            <label class="block text-xs text-gray-400 dark:text-gray-500 mb-1">密码 / 授权码</label>
            <UInput v-model="state.smtpPassword" type="password" class="w-full" />
          </div>
        </div>

        <div class="px-4 py-3 flex items-center justify-between gap-3 hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors">
          <span class="text-sm text-gray-700 dark:text-gray-300 min-w-0">企业微信通知</span>
          <UToggle v-model="state.enableWechatWebhook" color="primary" class="shrink-0" />
        </div>
        <div v-if="state.enableWechatWebhook" class="px-4 py-3 bg-gray-50 dark:bg-gray-700/30 border-t border-gray-100 dark:border-gray-600">
          <label class="block text-xs text-gray-400 dark:text-gray-500 mb-1">Webhook Key</label>
          <UInput v-model="state.wechatWebhookUrl" placeholder="73a***-***-***-***-***" class="w-full" />
        </div>
      </div>
    </section>

    <section class="space-y-1.5">
      <h2 class="px-1 text-xs text-gray-400 dark:text-gray-500">评论设置</h2>
      <div class="bg-gray-50 dark:bg-gray-800 rounded-xl shadow-sm overflow-hidden divide-y divide-gray-100 dark:divide-gray-700">
        <div>
          <div class="px-4 py-3 flex items-center justify-between gap-3 cursor-pointer hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors" @click="toggle('avatarSource')">
            <span class="text-sm text-gray-700 dark:text-gray-300 shrink-0">头像源地址</span>
            <div class="flex items-center gap-1 min-w-0">
              <span class="text-sm text-gray-400 dark:text-gray-500 truncate">{{ state.avatarSource || '默认 Gravatar 源' }}</span>
              <UIcon name="i-heroicons-chevron-right" :class="['w-4 h-4 text-gray-300 dark:text-gray-600 shrink-0 transition-transform', openKey === 'avatarSource' ? 'rotate-90' : '']" />
            </div>
          </div>
          <div v-show="openKey === 'avatarSource'" class="px-4 py-3 bg-gray-50 dark:bg-gray-700/30 border-t border-gray-100 dark:border-gray-600">
            <UInput v-model="state.avatarSource" placeholder="留空则使用默认 Gravatar 源（gravatar.loli.net）" class="w-full" />
          </div>
        </div>

        <div class="px-4 py-3 flex items-center justify-between gap-3 hover:bg-gray-100 dark:hover:bg-gray-700 transition-colors">
          <span class="text-sm text-gray-700 dark:text-gray-300 min-w-0">圆形头像</span>
          <UToggle v-model="state.useCircleAvatar" color="primary" class="shrink-0" />
        </div>
      </div>
    </section>

    <button
      class="w-full flex items-center justify-center gap-1.5 py-2.5 rounded-lg bg-[#07C160] text-white text-sm hover:opacity-90 transition-opacity disabled:opacity-60"
      :disabled="saving"
      @click="saveConfig"
    >
      <UIcon name="i-carbon-checkmark" class="w-4 h-4" />
      {{ saving ? '保存中...' : '保存设置' }}
    </button>
  </div>
</template>

<script setup lang="ts">
import type { SysConfigVO } from '~/types'
import { useMyFetch, useUpload } from '~/utils'
import { toast } from 'vue-sonner'

const focusMode = inject<Ref<boolean>>('focusMode', ref(false))
const sysConfig = useState<SysConfigVO>('sysConfig')

const state = reactive({
  title: '',
  favicon: '',
  beiAnNo: '',
  adminUserName: '',
  feedMaxItems: undefined as number | undefined,
  maxCommentLength: 300,
  memoMaxLength: 0,
  commentOrder: 'desc' as 'desc' | 'asc',
  timeFormat: 'timeAgo' as 'timeAgo' | 'time',
  css: '',
  js: '',
  enableAutoLoadNextPage: true,
  enableNewMemo: true,
  enableComment: true,
  enableRegister: false,
  enableMusicPlayer: true,
  enableGoogleRecaptcha: false,
  googleSiteKey: '',
  googleSecretKey: '',
  avatarSource: '',
  useCircleAvatar: false,
  enableS3: false,
  s3: {
    domain: '',
    endpoint: '',
    bucket: '',
    region: '',
    accessKey: '',
    secretKey: '',
    thumbnailSuffix: '',
  },
  enableEmail: false,
  smtpHost: '',
  smtpPort: '',
  smtpUsername: '',
  smtpPassword: '',
  enableWechatWebhook: false,
  wechatWebhookUrl: '',
})

const saving = ref(false)

// 手风琴：一次只展开一行，再次点击收起
const openKey = ref('')
const toggle = (key: string) => {
  openKey.value = openKey.value === key ? '' : key
}

const loadConfig = async () => {
  try {
    const config = await useMyFetch<SysConfigVO>('/sysConfig/getFull')
    if (config) {
      Object.assign(state, config)
      sysConfig.value = config
    }
  } catch (error) {
    console.error('加载配置失败:', error)
    toast.error('加载系统配置失败')
  }
}

const uploadFavicon = async (event: Event) => {
  const input = event.target as HTMLInputElement
  if (!input.files?.length) return

  try {
    const urls = await useUpload(input.files)
    if (urls.length > 0) {
      state.favicon = urls[0]
      toast.success('上传成功')
    }
  } catch (error) {
    toast.error('上传失败')
  }

  input.value = ''
}

const saveConfig = async () => {
  saving.value = true
  try {
    await useMyFetch('/sysConfig/save', { ...state })
    Object.assign(sysConfig.value || {}, state)
    toast.success('保存成功')
  } catch (error) {
    toast.error('保存失败')
  } finally {
    saving.value = false
  }
}

onMounted(() => loadConfig())
</script>
