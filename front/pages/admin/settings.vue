<template>
  <div class="space-y-6">
    <div class="flex items-center justify-between">
      <div class="flex items-center space-x-2 text-sm text-gray-500 dark:text-gray-400">
        <UIcon name="i-solar-settings-bold-duotone" class="w-5 h-5" />
        <span>系统配置</span>
      </div>
      <UButton
        color="primary"
        :loading="saving"
        @click="saveConfig"
      >
        保存配置
      </UButton>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4 lg:gap-5">
      <!-- 基本设置 -->
      <div class="bg-white dark:bg-gray-800 rounded-2xl shadow-sm border border-gray-100 dark:border-gray-700 overflow-hidden">
        <div class="px-5 py-4 border-b border-gray-100 dark:border-gray-700">
          <div class="flex items-center space-x-2.5">
            <UIcon name="i-solar-home-2-bold-duotone" class="w-4 h-4" />
            <h3 class="text-sm text-gray-900 dark:text-white">基本设置</h3>
          </div>
        </div>
        <div class="px-5 py-4 space-y-4">
          <UFormGroup label="网站标题" name="title">
            <UInput v-model="state.title" placeholder="输入网站标题" />
          </UFormGroup>

          <UFormGroup label="备案号" name="beiAnNo">
            <UInput v-model="state.beiAnNo" placeholder="没有可以不填写" />
          </UFormGroup>

          <UFormGroup label="管理账号用户名" name="adminUserName">
            <UInput v-model="state.adminUserName" />
          </UFormGroup>

          <UFormGroup label="Favicon" name="favicon">
            <div class="flex items-center space-x-3">
              <UAvatar :src="state.favicon" size="lg" />
              <div class="flex-1 space-y-2">
                <UInput v-model="state.favicon" placeholder="输入图标地址或上传" />
                <label class="cursor-pointer inline-block">
                  <UInput type="file" @change="uploadFavicon" accept="image/*" class="hidden" />
                  <UButton size="xs" color="gray" icon="i-heroicons-arrow-up-tray">上传图标</UButton>
                </label>
              </div>
            </div>
          </UFormGroup>
        </div>
      </div>

      <!-- 内容设置 -->
      <div class="bg-white dark:bg-gray-800 rounded-2xl shadow-sm border border-gray-100 dark:border-gray-700 overflow-hidden">
        <div class="px-5 py-4 border-b border-gray-100 dark:border-gray-700">
          <div class="flex items-center space-x-2.5">
            <UIcon name="i-solar-document-text-bold-duotone" class="w-4 h-4" />
            <h3 class="text-sm text-gray-900 dark:text-white">内容设置</h3>
          </div>
        </div>
        <div class="px-5 py-4 space-y-4">
          <UFormGroup label="Feed最大条数" name="feedMaxItems" description="RSS订阅显示的最大条数">
            <UInput v-model.number="state.feedMaxItems" placeholder="留空则默认(15条)" type="number" />
          </UFormGroup>

          <UFormGroup label="评论最大字数" name="maxCommentLength">
            <UInput v-model.number="state.maxCommentLength" type="number" />
          </UFormGroup>

          <UFormGroup label="发言最大字符数" name="memoMaxLength" description="填0时则不限制">
            <UInput v-model.number="state.memoMaxLength" placeholder="0表示不限制" type="number" />
          </UFormGroup>

          <UFormGroup label="评论排序方式" name="commentOrder">
            <USelectMenu
              v-model="state.commentOrder"
              :options="[
                {label:'倒序,越晚发布越靠前',value:'desc'},
                {label:'正序,越早发布越靠前',value:'asc'}
              ]"
              value-attribute="value"
              option-attribute="label"
              class="w-full"
            />
          </UFormGroup>

          <UFormGroup label="日期格式" name="timeFormat">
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
          </UFormGroup>
        </div>
      </div>

      <!-- 功能开关 -->
      <div class="bg-white dark:bg-gray-800 rounded-2xl shadow-sm border border-gray-100 dark:border-gray-700 overflow-hidden">
        <div class="px-5 py-4 border-b border-gray-100 dark:border-gray-700">
          <div class="flex items-center space-x-2.5">
            <UIcon name="i-solar-tuning-2-bold-duotone" class="w-4 h-4" />
            <h3 class="text-sm text-gray-900 dark:text-white">功能开关</h3>
          </div>
        </div>
        <div class="px-5 py-4 space-y-3">
          <div class="flex items-center justify-between py-2">
            <div>
              <p class="font-medium text-gray-900 dark:text-white">自动加载内容</p>
              <p class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">滚动时自动加载更多内容</p>
            </div>
            <UToggle v-model="state.enableAutoLoadNextPage" color="primary" />
          </div>

          <div class="flex items-center justify-between py-2">
            <div>
              <p class="font-medium text-gray-900 dark:text-white">新布局模式</p>
              <p class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">以列表形式展示用户动态</p>
            </div>
            <UToggle v-model="state.enableNewMemo" color="primary" />
          </div>

          <div class="flex items-center justify-between py-2">
            <div>
              <p class="font-medium text-gray-900 dark:text-white">评论功能</p>
              <p class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">允许用户对动态进行评论</p>
            </div>
            <UToggle v-model="state.enableComment" color="primary" />
          </div>

          <div class="flex items-center justify-between py-2">
            <div>
              <p class="font-medium text-gray-900 dark:text-white">开放注册</p>
              <p class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">允许新用户注册账号</p>
            </div>
            <UToggle v-model="state.enableRegister" color="primary" />
          </div>

          <div class="flex items-center justify-between py-2">
            <div>
              <p class="font-medium text-gray-900 dark:text-white">侧边悬浮导航</p>
              <p class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">切换为底部悬浮导航</p>
            </div>
            <UToggle v-model="state.enableHorizontalNav" color="primary" />
          </div>
        </div>
      </div>

      <!-- 自定义代码 -->
      <div class="bg-white dark:bg-gray-800 rounded-2xl shadow-sm border border-gray-100 dark:border-gray-700 overflow-hidden">
        <div class="px-5 py-4 border-b border-gray-100 dark:border-gray-700">
          <div class="flex items-center space-x-2.5">
            <UIcon name="i-solar-code-bold-duotone" class="w-4 h-4" />
            <h3 class="text-sm text-gray-900 dark:text-white">自定义代码</h3>
          </div>
        </div>
        <div class="px-5 py-4 space-y-4">
          <UFormGroup label="自定义CSS" name="css" description="将注入到页面head中">
            <UTextarea v-model="state.css" :rows="5" placeholder="/* 输入自定义CSS */" class="font-mono text-sm" />
          </UFormGroup>

          <UFormGroup label="自定义JS" name="js" description="将在页面加载时执行">
            <UTextarea v-model="state.js" :rows="5" placeholder="// 输入自定义JS" class="font-mono text-sm" />
          </UFormGroup>
        </div>
      </div>

      <!-- 安全设置 -->
      <div class="bg-white dark:bg-gray-800 rounded-2xl shadow-sm border border-gray-100 dark:border-gray-700 overflow-hidden">
        <div class="px-5 py-4 border-b border-gray-100 dark:border-gray-700">
          <div class="flex items-center space-x-2.5">
            <UIcon name="i-solar-shield-check-bold-duotone" class="w-4 h-4" />
            <h3 class="text-sm text-gray-900 dark:text-white">安全设置</h3>
          </div>
        </div>
        <div class="px-5 py-4 space-y-4">
          <div class="flex items-center justify-between py-2">
            <div>
              <p class="font-medium text-gray-900 dark:text-white">Google Recaptcha</p>
              <p class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">防止恶意注册和评论</p>
            </div>
            <UToggle v-model="state.enableGoogleRecaptcha" color="red" />
          </div>

          <template v-if="state.enableGoogleRecaptcha">
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <UFormGroup label="Site Key" name="googleSiteKey">
                <UInput v-model="state.googleSiteKey" />
              </UFormGroup>

              <UFormGroup label="Secret Key" name="googleSecretKey">
                <UInput v-model="state.googleSecretKey" type="password" />
              </UFormGroup>
            </div>
          </template>
        </div>
      </div>

      <!-- S3存储配置 -->
      <div class="bg-white dark:bg-gray-800 rounded-2xl shadow-sm border border-gray-100 dark:border-gray-700 overflow-hidden">
        <div class="px-5 py-4 border-b border-gray-100 dark:border-gray-700">
          <div class="flex items-center space-x-2.5">
            <UIcon name="i-solar-cloud-upload-bold-duotone" class="w-4 h-4" />
            <h3 class="text-sm text-gray-900 dark:text-white">S3存储配置</h3>
          </div>
        </div>
        <div class="px-5 py-4 space-y-4">
          <div class="flex items-center justify-between py-2">
            <div>
              <p class="font-medium text-gray-900 dark:text-white">启用S3存储</p>
              <p class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">使用云存储服务上传文件</p>
            </div>
            <UToggle v-model="state.enableS3" color="cyan" />
          </div>

          <template v-if="state.enableS3">
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <UFormGroup label="Bucket 域名" name="s3.domain" description="资源访问地址">
                <UInput v-model="state.s3.domain" placeholder="https://bucket.oss-cn-hangzhou.aliyuncs.com" />
              </UFormGroup>

              <UFormGroup label="Endpoint 地址" name="s3.endpoint">
                <UInput v-model="state.s3.endpoint" placeholder="https://oss-cn-hangzhou.aliyuncs.com" />
              </UFormGroup>

              <UFormGroup label="Bucket 名称" name="s3.bucket">
                <UInput v-model="state.s3.bucket" placeholder="my-bucket" />
              </UFormGroup>

              <UFormGroup label="Bucket 地区" name="s3.region">
                <UInput v-model="state.s3.region" placeholder="oss-cn-hangzhou" />
              </UFormGroup>

              <UFormGroup label="AccessKey" name="s3.accessKey">
                <UInput v-model="state.s3.accessKey" />
              </UFormGroup>

              <UFormGroup label="SecretKey" name="s3.secretKey">
                <UInput v-model="state.s3.secretKey" type="password" />
              </UFormGroup>
            </div>

            <UFormGroup label="图片缩略图后缀" name="s3.thumbnailSuffix" description="访问缩略图时会追加在图片地址后">
              <UInput v-model="state.s3.thumbnailSuffix" placeholder="?x-oss-process=image/resize,w_200" />
            </UFormGroup>
          </template>
        </div>
      </div>

      <!-- 通知设置 -->
      <div class="bg-white dark:bg-gray-800 rounded-2xl shadow-sm border border-gray-100 dark:border-gray-700 overflow-hidden">
        <div class="px-5 py-4 border-b border-gray-100 dark:border-gray-700">
          <div class="flex items-center space-x-2.5">
            <UIcon name="i-solar-letter-bold-duotone" class="w-4 h-4" />
            <h3 class="text-sm text-gray-900 dark:text-white">通知设置</h3>
          </div>
        </div>
        <div class="px-5 py-4 space-y-4">
          <div class="flex items-center justify-between py-2">
            <div>
              <p class="font-medium text-gray-900 dark:text-white">邮件通知</p>
              <p class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">通过邮件发送通知</p>
            </div>
            <UToggle v-model="state.enableEmail" color="yellow" />
          </div>

          <template v-if="state.enableEmail">
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <UFormGroup label="SMTP服务器" name="smtpHost">
                <UInput v-model="state.smtpHost" placeholder="smtp.qq.com" />
              </UFormGroup>

              <UFormGroup label="端口" name="smtpPort">
                <UInput v-model="state.smtpPort" placeholder="465" />
              </UFormGroup>

              <UFormGroup label="用户名" name="smtpUsername">
                <UInput v-model="state.smtpUsername" placeholder="email@example.com" />
              </UFormGroup>

              <UFormGroup label="密码/授权码" name="smtpPassword">
                <UInput v-model="state.smtpPassword" type="password" />
              </UFormGroup>
            </div>
          </template>

          <div class="flex items-center justify-between py-2 pt-4">
            <div>
              <p class="font-medium text-gray-900 dark:text-white">企业微信通知</p>
              <p class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">有评论/回复时及时推送</p>
            </div>
            <UToggle v-model="state.enableWechatWebhook" color="green" />
          </div>

          <template v-if="state.enableWechatWebhook">
            <UFormGroup label="Webhook Key" name="wechatWebhookUrl">
              <UInput v-model="state.wechatWebhookUrl" placeholder="73a***-***-***-***-***" />
            </UFormGroup>
          </template>
        </div>
      </div>

      <!-- 评论设置 -->
      <div class="bg-white dark:bg-gray-800 rounded-2xl shadow-sm border border-gray-100 dark:border-gray-700 overflow-hidden">
        <div class="px-5 py-4 border-b border-gray-100 dark:border-gray-700">
          <div class="flex items-center space-x-2.5">
            <UIcon name="i-solar-chat-round-dots-bold-duotone" class="w-4 h-4" />
            <h3 class="text-sm text-gray-900 dark:text-white">评论设置</h3>
          </div>
        </div>
        <div class="px-5 py-4 space-y-4">
          <UFormGroup label="头像源地址" name="avatarSource" description="留空则使用默认 Gravatar 源(gravatar.loli.net)，可填入自定义镜像地址">
            <UInput v-model="state.avatarSource" placeholder="https://gravatar.loli.net/avatar/" />
          </UFormGroup>
          <div class="flex items-center justify-between py-2">
            <div>
              <p class="font-medium text-gray-900 dark:text-white">圆形头像</p>
              <p class="text-xs text-gray-500 dark:text-gray-400 mt-0.5">开启后用户头像显示为圆形，关闭则为小圆角</p>
            </div>
            <UToggle v-model="state.useCircleAvatar" color="primary" />
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { SysConfigVO } from '~/types'
import { useMyFetch, useUpload } from '~/utils'
import { toast } from 'vue-sonner'

definePageMeta({
  layout: 'admin',
})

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
  enableHorizontalNav: false,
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
