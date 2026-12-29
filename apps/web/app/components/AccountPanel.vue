<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { useAccounts, type Command, type ProviderReturn } from '#ui/accounts'

// The account of the person: signing in, the profile, the ways to sign in, personal keys and the
// deletion. The logic comes from the UI library. This component arranges it for one page.
const props = defineProps<{ mode: 'sign-in' | 'settings' | 'return'; handoff?: ProviderReturn }>()
const { t, locale } = useI18n()
const localePath = useLocalePath()
const labels = useAccountLabels()
const session = useSessionStore()
const { $accounts } = useNuxtApp()

const confirmed = ref(false)
const problem = ref('')
const actions = { confirmationMail: false }
const config = withConfirmedDeletion(
  props.mode === 'sign-in' ? { ...$accounts, returnTo: localePath('/') } : $accounts,
  () => gone.value,
  () => {
    confirmed.value = false
    void impact.refetch()
  },
)
const state = useAccounts(
  config,
  () => labels.value,
  () => actions,
  undefined,
  props.handoff,
)
const deleting = computed(() => state.selected?.action === 'deletion')
const impact = useDeletionImpactQuery(deleting)
const organizations = computed(() => impact.data.value ?? [])
const gone = computed(() => organizations.value.filter((o) => o.deleted).map((o) => o.id))
// A yes counts for the list that was on the screen.
watch(
  () => gone.value.join(),
  () => (confirmed.value = false),
)
watch(deleting, (now) => {
  confirmed.value = false
  problem.value = ''
  if (now) void impact.refetch()
})

const methods = computed(() => state.snapshot?.methods)
const ofKeys = (c: Command) => c.action === 'create_api_key' || c.action === 'revoke'
const visible = computed(() =>
  state.choices.filter((c) => {
    if (props.mode === 'return' || c.action === 'logout') return false
    if (props.mode === 'sign-in') return ['provider', 'login', 'passkey'].includes(c.action)
    if (!methods.value) return false
    return !(c.action === 'setup_totp' && methods.value.totp_enabled)
  }),
)
// The provider first: a new person has no other way in.
const signIn = computed(() =>
  [...visible.value].sort((a, b) => Number(b.action === 'provider') - Number(a.action === 'provider')),
)
const links = computed(() => visible.value.filter((c) => c.action === 'link_oidc'))
function linkProvider(id: string) {
  const command = links.value.find((c) => c.target === id)
  if (command) state.choose(command)
}
const security = computed(() =>
  visible.value.filter((c) => !ofKeys(c) && c.action !== 'deletion' && c.action !== 'link_oidc'),
)
const keys = computed(() => visible.value.filter(ofKeys))
const deletion = computed(() => visible.value.filter((c) => c.action === 'deletion'))
const secret = computed(() => state.result.secret)
const codes = computed(() => state.result.codes?.join('\n'))

watch(
  () => state.snapshot,
  async (snapshot, previous) => {
    if (!snapshot) return
    const account = snapshot.account
    if (account) {
      session.deleted = false
      // Another tab can have changed the person. Nothing of the one before may stay.
      if (session.me && session.me.id !== account.id) session.clear()
      if (props.mode === 'sign-in') {
        session.clear()
        await navigateTo(localePath('/'))
        return
      }
      const before = previous?.account
      if (
        before &&
        (before.displayName !== account.displayName || before.pictureVersion !== account.pictureVersion)
      ) {
        await session.refresh()
        void picture.refetch()
      }
    } else if (props.mode !== 'sign-in') {
      session.clear()
      // On the return page, the library goes back to the page before, and the guard to the sign-in.
      if (props.mode === 'settings') await navigateTo(localePath('/sign-in'))
    }
  },
)
const picture = usePictureQuery()

// The way back from the provider names no language, so the tab remembers it.
function keepLanguage() {
  sessionStorage.setItem(returnLanguageKey, locale.value)
}

// Signing in at the provider has nothing to fill in, so the browser leaves at once.
function choose(command: Command) {
  state.choose(command)
  if (command.action !== 'provider') return
  keepLanguage()
  void state.submit({})
}
const leaving = computed(() => state.selected?.action === 'provider' && state.pending)

function submit(values: Parameters<typeof state.submit>[0], method: string) {
  problem.value = ''
  // A proof at the provider leaves the page. The yes belongs to the request after it.
  const proving = !state.verified && method.startsWith('provider:')
  const last = deleting.value && !proving
  if (last && (!impact.data.value || !confirmed.value)) {
    problem.value = t('accounts.delete.missing')
    return
  }
  // A personal key can only read.
  const sent = state.selected?.action === 'create_api_key' ? { ...values, scope: 'read' } : values
  keepLanguage()
  void state.submit(sent, method).then(() => {
    if (last) session.deleted = state.message === labels.value.accepted
  })
}

const trigger = ref<HTMLElement>()
function remember(event: MouseEvent) {
  if (event.target instanceof Element) trigger.value = event.target.closest('button') ?? undefined
}
// A value that is shown once stays when somebody clicks beside the dialog.
function keepValue(event: Event) {
  if (secret.value || codes.value) event.preventDefault()
}
</script>

<template>
  <div class="grid min-w-0 gap-6" @click.capture="remember">
    <p v-if="!state.selected" role="status" class="text-sm empty:hidden">{{ state.message }}</p>
    <div v-if="!state.snapshot && !state.pending">
      <UiButton class="max-md:h-11" @click="state.reload">{{ labels.retry }}</UiButton>
    </div>
    <CustomAccountActions
      v-if="mode === 'sign-in' && signIn.length"
      :commands="signIn"
      :labels="labels"
      :pending="state.pending"
      @choose="choose"
    />
    <div
      v-if="mode === 'return' && state.returning && !state.selected && !state.pending && !secret && !codes"
    >
      <UiButton class="max-md:h-11" @click="state.dismiss">{{ t('accounts.back') }}</UiButton>
    </div>
    <template v-if="mode === 'settings' && state.snapshot?.account">
      <CustomProfileEditor
        v-if="labels.editor"
        :key="state.snapshot.account.id"
        :account="state.snapshot.account"
        :state="state"
        :labels="labels.editor"
        :cancel="labels.cancel"
      />
      <section class="grid min-w-0 gap-3" aria-labelledby="account-security">
        <h3 id="account-security" class="font-medium">{{ labels.security }}</h3>
        <p class="text-sm text-muted-foreground">{{ t('accounts.securityText') }}</p>
        <ul v-if="methods?.identities.items.length" class="space-y-1 text-sm">
          <li v-for="(identity, i) in methods.identities.items" :key="i" class="break-all">
            {{
              t('accounts.linked', {
                provider: identity.provider?.display_name ?? labels.unknownProvider,
                email: identity.email ?? '',
              })
            }}
          </li>
        </ul>
        <p v-if="methods?.totp_enabled" class="text-sm">
          {{ t('accounts.remainingCodes', { count: methods.recovery_codes_remaining }) }}
        </p>
        <CustomSignInButtons
          v-if="links.length"
          :providers="
            (state.snapshot?.offered.providers ?? [])
              .filter((p) => links.some((c) => c.target === p.id))
              .map((p) => ({ id: p.id, name: p.display_name, kind: p.kind }))
          "
          :label="labels.link_oidc"
          :disabled="state.pending"
          @choose="linkProvider"
        />
        <CustomAccountActions
          :commands="security"
          :labels="labels"
          :pending="state.pending"
          @choose="state.choose"
        />
      </section>
      <section class="grid min-w-0 gap-3" aria-labelledby="account-keys">
        <h3 id="account-keys" class="font-medium">{{ labels.apiKeys }}</h3>
        <p class="text-sm text-muted-foreground">{{ t('accounts.keysText') }}</p>
        <p v-if="!state.snapshot.keys.length" class="text-sm">{{ labels.emptyKeys }}</p>
        <CustomAccountActions
          :commands="keys"
          :labels="labels"
          :pending="state.pending"
          @choose="state.choose"
        />
      </section>
      <section class="grid min-w-0 gap-3" aria-labelledby="account-deletion">
        <h3 id="account-deletion" class="font-medium">{{ labels.deletion }}</h3>
        <p class="text-sm text-muted-foreground">{{ t('accounts.delete.text') }}</p>
        <CustomAccountActions
          :commands="deletion"
          :labels="labels"
          :pending="state.pending"
          @choose="state.choose"
        />
      </section>
    </template>
    <UiDialog
      :open="Boolean((state.selected && !leaving) || secret || codes)"
      @update:open="!$event && state.dismiss()"
    >
      <CustomDialogContent
        class="max-h-[90dvh] overflow-y-auto"
        :close-label="labels.dismiss"
        @close-auto-focus.prevent="trigger?.focus()"
        @interact-outside="keepValue"
      >
        <template v-if="state.selected">
          <TotpSetup v-if="state.result.setup" :uri="state.result.setup" />
          <template v-if="deleting">
            <p v-if="impact.error.value" role="alert" class="text-sm">
              {{ t(errorMessageKey(impact.error.value)) }}
            </p>
            <DeletionImpact
              v-else-if="impact.data.value"
              v-model="confirmed"
              :organizations="organizations"
            />
            <p v-if="problem" role="alert" class="text-sm">{{ problem }}</p>
          </template>
          <CustomAccountForm
            :key="state.selected.action"
            :command="state.selected"
            :state="state"
            :labels="labels"
            @submit="submit"
          />
        </template>
        <template v-else-if="secret || codes">
          <UiDialogTitle class="pe-8">{{
            secret ? t('accounts.secretTitle') : t('accounts.codesTitle')
          }}</UiDialogTitle>
          <UiDialogDescription>{{ secret ? labels.secret : labels.codes }}</UiDialogDescription>
          <CopyBlock
            :label="secret ? labels.create_api_key : labels.recovery"
            :value="secret ?? codes ?? ''"
          />
          <UiDialogClose as-child>
            <UiButton class="max-md:h-11">{{ t('accounts.saved') }}</UiButton>
          </UiDialogClose>
        </template>
      </CustomDialogContent>
    </UiDialog>
  </div>
</template>
