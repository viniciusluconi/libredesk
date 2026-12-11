<template>
  <div class="space-y-6">
    <div v-if="loading" class="flex items-center gap-2 text-sm text-muted-foreground">
      <Spinner size="sm" />
      {{ $t('admin.inbox.whatsapp.embeddedSignup.loading') }}
    </div>

    <!-- The Meta app is not set up yet -->
    <div v-else-if="!config.configured" class="box p-4 space-y-4">
      <div class="space-y-1">
        <p class="font-medium">{{ $t('admin.inbox.whatsapp.embeddedSignup.setupTitle') }}</p>
        <p class="text-sm text-muted-foreground">
          {{ $t('admin.inbox.whatsapp.embeddedSignup.setupDescription') }}
        </p>
      </div>
      <template v-if="canManageSettings">
        <div class="space-y-2">
          <Label for="es-app-id">{{ $t('admin.inbox.whatsapp.embeddedSignup.appId') }}</Label>
          <Input id="es-app-id" v-model="settings.appId" autocomplete="off" />
        </div>
        <div class="space-y-2">
          <Label for="es-app-secret">{{ $t('admin.inbox.whatsapp.embeddedSignup.appSecret') }}</Label>
          <Input id="es-app-secret" v-model="settings.appSecret" type="password" autocomplete="new-password" />
        </div>
        <div class="space-y-2">
          <Label for="es-config-id">{{ $t('admin.inbox.whatsapp.embeddedSignup.configId') }}</Label>
          <Input id="es-config-id" v-model="settings.configId" autocomplete="off" />
          <p class="text-xs text-muted-foreground">
            {{ $t('admin.inbox.whatsapp.embeddedSignup.configIdHelp') }}
          </p>
        </div>
        <Button type="button" :is-loading="savingSettings" :disabled="!canSaveSettings" @click="saveSettings">
          {{ $t('globals.messages.save') }}
        </Button>
      </template>
      <p v-else class="text-sm">{{ $t('admin.inbox.whatsapp.embeddedSignup.askAdmin') }}</p>
    </div>

    <!-- Connect -->
    <template v-else>
      <div class="space-y-2">
        <Label for="es-name">{{ $t('globals.terms.name') }}</Label>
        <Input
          id="es-name"
          v-model="name"
          :placeholder="$t('admin.inbox.whatsapp.embeddedSignup.namePlaceholder')"
        />
      </div>

      <SwitchField
        :title="$t('admin.inbox.whatsapp.embeddedSignup.businessApp')"
        :description="$t('admin.inbox.whatsapp.embeddedSignup.businessAppDescription')"
        :checked="businessApp"
        @update:checked="businessApp = $event"
      />

      <div v-if="businessApp" class="box p-4 space-y-4">
        <ol class="list-decimal pl-5 space-y-1 text-sm">
          <li>{{ $t('admin.inbox.whatsapp.embeddedSignup.step1') }}</li>
          <li>{{ $t('admin.inbox.whatsapp.embeddedSignup.step2') }}</li>
          <li>{{ $t('admin.inbox.whatsapp.embeddedSignup.step3') }}</li>
          <li>{{ $t('admin.inbox.whatsapp.embeddedSignup.step4') }}</li>
        </ol>
        <SwitchField
          :title="$t('admin.inbox.whatsapp.embeddedSignup.syncContacts')"
          :checked="syncContacts"
          @update:checked="syncContacts = $event"
        />
        <SwitchField
          :title="$t('admin.inbox.whatsapp.embeddedSignup.syncHistory')"
          :description="$t('admin.inbox.whatsapp.embeddedSignup.syncHistoryDescription')"
          :checked="syncHistory"
          @update:checked="syncHistory = $event"
        />
      </div>

      <div class="flex flex-wrap items-center gap-3">
        <Button type="button" :is-loading="connecting" :disabled="connecting" @click="connect">
          <WhatsAppIcon class="size-4 mr-2" />
          {{ $t('admin.inbox.whatsapp.embeddedSignup.connect') }}
        </Button>
        <span v-if="status" class="text-sm text-muted-foreground">{{ status }}</span>
      </div>
      <p class="text-xs text-muted-foreground">
        {{ $t('admin.inbox.whatsapp.embeddedSignup.popupHint') }}
      </p>
    </template>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Input } from '@shared-ui/components/ui/input/index.js'
import { Label } from '@shared-ui/components/ui/label'
import { Button } from '@shared-ui/components/ui/button/index.js'
import { Spinner } from '@shared-ui/components/ui/spinner'
import SwitchField from '@shared-ui/components/SwitchField.vue'
import WhatsAppIcon from '@main/components/icons/WhatsAppIcon.vue'
import { handleHTTPError } from '@shared-ui/utils/http.js'
import { useUserStore } from '@main/stores/user'
import { useEmitter } from '@main/composables/useEmitter'
import { EMITTER_EVENTS } from '@main/constants/emitterEvents.js'
import api from '@main/api'

const emit = defineEmits(['connected'])

const FB_SDK_URL = 'https://connect.facebook.net/en_US/sdk.js'
const SESSION_EVENT = 'WA_EMBEDDED_SIGNUP'
const FINISH_EVENTS = ['FINISH', 'FINISH_ONLY_WABA', 'FINISH_WHATSAPP_BUSINESS_APP_ONBOARDING']
// The session event and the login callback can arrive in either order.
const SESSION_WAIT_MS = 15000

const { t } = useI18n()
const emitter = useEmitter()
const userStore = useUserStore()

const loading = ref(true)
const config = ref({ configured: false })
const settings = reactive({ appId: '', appSecret: '', configId: '' })
const savingSettings = ref(false)
const name = ref('')
const businessApp = ref(true)
const syncContacts = ref(true)
const syncHistory = ref(true)
const connecting = ref(false)
const status = ref('')

let session = null
let sessionWaiters = []

const canManageSettings = computed(() => userStore.can('general_settings:manage'))
const canSaveSettings = computed(
  () => settings.appId.trim() && settings.configId.trim() && settings.appSecret.trim()
)

const toastError = (description) =>
  emitter.emit(EMITTER_EVENTS.SHOW_TOAST, { variant: 'destructive', description })

async function loadConfig () {
  loading.value = true
  try {
    const resp = await api.getWhatsAppEmbeddedSignupConfig()
    config.value = resp.data.data
    if (!config.value.configured && canManageSettings.value) {
      const s = (await api.getWhatsAppEmbeddedSignupSettings()).data.data
      settings.appId = s['whatsapp.embedded_signup.app_id'] || ''
      settings.appSecret = s['whatsapp.embedded_signup.app_secret'] || ''
      settings.configId = s['whatsapp.embedded_signup.config_id'] || ''
    }
  } catch (error) {
    toastError(handleHTTPError(error).message)
  } finally {
    loading.value = false
  }
}

async function saveSettings () {
  savingSettings.value = true
  try {
    await api.updateWhatsAppEmbeddedSignupSettings({
      'whatsapp.embedded_signup.app_id': settings.appId.trim(),
      'whatsapp.embedded_signup.app_secret': settings.appSecret.trim(),
      'whatsapp.embedded_signup.config_id': settings.configId.trim()
    })
    emitter.emit(EMITTER_EVENTS.SHOW_TOAST, { description: t('globals.messages.savedSuccessfully') })
    await loadConfig()
  } catch (error) {
    toastError(handleHTTPError(error).message)
  } finally {
    savingSettings.value = false
  }
}

let sdkPromise = null
function loadFacebookSDK () {
  if (window.FB) return Promise.resolve(window.FB)
  if (sdkPromise) return sdkPromise
  sdkPromise = new Promise((resolve, reject) => {
    window.fbAsyncInit = () => {
      window.FB.init({
        appId: config.value.app_id,
        autoLogAppEvents: true,
        xfbml: false,
        version: config.value.api_version
      })
      resolve(window.FB)
    }
    const script = document.createElement('script')
    script.src = FB_SDK_URL
    script.async = true
    script.defer = true
    script.crossOrigin = 'anonymous'
    script.onerror = () => {
      sdkPromise = null
      reject(new Error(t('admin.inbox.whatsapp.embeddedSignup.error.sdk')))
    }
    document.body.appendChild(script)
  })
  return sdkPromise
}

function onMessage (event) {
  if (typeof event.origin !== 'string' || !event.origin.endsWith('facebook.com')) return
  let data
  try {
    data = typeof event.data === 'string' ? JSON.parse(event.data) : event.data
  } catch {
    return
  }
  if (!data || data.type !== SESSION_EVENT) return
  if (FINISH_EVENTS.includes(data.event)) {
    session = {
      wabaId: data.data?.waba_id || '',
      phoneNumberId: data.data?.phone_number_id || '',
      businessApp: data.event === 'FINISH_WHATSAPP_BUSINESS_APP_ONBOARDING'
    }
    sessionWaiters.forEach((resolve) => resolve(session))
    sessionWaiters = []
  } else if (data.event === 'CANCEL') {
    status.value = t('admin.inbox.whatsapp.embeddedSignup.cancelled')
  } else if (data.event === 'ERROR') {
    toastError(data.data?.error_message || t('globals.messages.somethingWentWrong'))
  }
}

function waitForSession () {
  if (session) return Promise.resolve(session)
  return new Promise((resolve) => {
    sessionWaiters.push(resolve)
    setTimeout(() => resolve(session), SESSION_WAIT_MS)
  })
}

async function connect () {
  connecting.value = true
  status.value = ''
  session = null
  try {
    const FB = await loadFacebookSDK()
    const extras = { setup: {}, sessionInfoVersion: '3' }
    if (businessApp.value) extras.featureType = 'whatsapp_business_app_onboarding'
    const code = await new Promise((resolve) => {
      FB.login(
        (response) => resolve(response?.authResponse?.code || ''),
        {
          config_id: config.value.config_id,
          response_type: 'code',
          override_default_response_type: true,
          extras
        }
      )
    })
    if (!code) {
      status.value = t('admin.inbox.whatsapp.embeddedSignup.cancelled')
      return
    }
    status.value = t('admin.inbox.whatsapp.embeddedSignup.finishing')
    const info = await waitForSession()
    if (!info?.wabaId) {
      toastError(t('admin.inbox.whatsapp.embeddedSignup.error.noAccount'))
      status.value = ''
      return
    }
    const resp = await api.connectWhatsAppEmbeddedSignup({
      code,
      waba_id: info.wabaId,
      phone_number_id: info.phoneNumberId,
      name: name.value.trim(),
      business_app: info.businessApp || businessApp.value,
      sync_contacts: syncContacts.value,
      sync_history: syncHistory.value
    })
    status.value = ''
    emitter.emit(EMITTER_EVENTS.SHOW_TOAST, {
      description: t('admin.inbox.whatsapp.embeddedSignup.connected')
    })
    emit('connected', resp.data.data)
  } catch (error) {
    status.value = ''
    toastError(handleHTTPError(error).message)
  } finally {
    connecting.value = false
  }
}

onMounted(() => {
  window.addEventListener('message', onMessage)
  loadConfig()
})

onBeforeUnmount(() => {
  window.removeEventListener('message', onMessage)
})
</script>
