<!-- SPDX-License-Identifier: Elastic-2.0 -->
<script setup lang="ts">
import { useAccounts, type Command, type ProviderReturn } from '#ui/accounts'

// The account of the person: signing in, the profile, the ways to sign in, personal keys and the
// deletion. The logic comes from the UI library. This component arranges it for one page.
const props = defineProps<{ mode: 'sign-in' | 'settings' | 'return'; handoff?: ProviderReturn }>()
const { t, locale } = useI18n()
const localePath = useLocalePath()
const mailDeletion = ref(false)
const labels = useAccountLabels(mailDeletion)
const session = useSessionStore()
const { $accounts } = useNuxtApp()

const signedIn = ref(false)
const impact = useDeletionImpactQuery(signedIn)
const address = computed(() => impact.data.value?.address_confirmation_required === true)
const organizations = computed(() => impact.data.value?.organizations ?? [])
const names = (items: typeof organizations.value) =>
  new Intl.ListFormat(locale.value).format(items.map((o) => o.name))
const owners = computed(() => organizations.value.filter((o) => o.blocking))
const blocked = computed(() => {
  if (impact.error.value) return t(errorMessageKey(impact.error.value))
  if (!impact.data.value) return labels.value.pending
  if (owners.value.length) return t('accounts.delete.blocked', { names: names(owners.value) })
  if (address.value) return t('accounts.delete.address')
  return undefined
})
const consequences = computed(() => {
  const gone = organizations.value.filter((o) => o.deleted)
  const stay = organizations.value.filter((o) => !o.deleted)
  return [
    gone.length ? t('accounts.delete.gone', { names: names(gone) }) : '',
    stay.length ? t('accounts.delete.stay', { names: names(stay) }) : '',
    t('accounts.delete.consequences'),
  ]
    .filter(Boolean)
    .join(' ')
})
let shown: string[] = []
const config = withConfirmedDeletion(
  props.mode === 'sign-in' ? { ...$accounts, returnTo: localePath('/') } : $accounts,
  () => shown,
  () => {
    void impact.refetch()
  },
)
const state = useAccounts(
  config,
  () => labels.value,
  () => ({ confirmationMail: address.value }),
  undefined,
  props.handoff,
  () => locale.value,
)
const deleting = computed(() => state.selected?.action === 'deletion')
watchEffect(() => {
  mailDeletion.value = deleting.value && !!state.snapshot?.deletion?.email_confirmation_required
  if (deleting.value && blocked.value && !state.pending && props.mode === 'settings') state.dismiss()
})
watch(
  () => state.snapshot?.account,
  (account) => {
    signedIn.value = !!account && props.mode !== 'sign-in'
  },
)
// The proof can take time. Send the set shown when the person submitted the dialog.
watch(
  () => state.pending,
  (pending) => {
    if (pending && deleting.value) {
      shown = organizations.value.filter((o) => o.deleted).map((o) => o.id)
      keepLanguage()
    }
  },
  { flush: 'sync' },
)
watch(
  () => state.message,
  (message) => {
    if (message === labels.value.accepted) session.deleted = true
  },
  { flush: 'sync' },
)
const confirmation = computed(() => state.choices.filter((c) => c.action === 'sendMail'))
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
  visible.value.filter(
    (c) => !ofKeys(c) && c.action !== 'sendMail' && c.action !== 'deletion' && c.action !== 'link_oidc',
  ),
)
const keys = computed(() => visible.value.filter(ofKeys))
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
  // A personal key can only read.
  const sent = state.selected?.action === 'create_api_key' ? { ...values, scope: 'read' } : values
  keepLanguage()
  void state.submit(sent, method)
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
      v-if="
        mode === 'return' &&
        state.returning &&
        (!state.selected || (deleting && blocked)) &&
        !state.pending &&
        !secret &&
        !codes
      "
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
    </template>
    <Teleport
      v-if="mode !== 'sign-in' && state.snapshot?.account"
      defer
      to="#account-danger"
      :disabled="mode === 'return'"
    >
      <div class="grid gap-3">
        <CustomAccountDeletion
          :state="state"
          :labels="labels"
          :locale="locale"
          :blocked="blocked"
          :consequences="consequences"
        >
          <template #export><AccountExport /></template>
        </CustomAccountDeletion>
        <CustomAccountActions
          v-if="address && !owners.length && !state.returning && confirmation.length"
          :commands="confirmation"
          :labels="labels"
          :pending="state.pending"
          @choose="state.choose"
        />
        <UiButton v-if="impact.error.value" @click="impact.refetch()">{{ labels.retry }}</UiButton>
      </div>
    </Teleport>
    <UiDialog
      :open="Boolean((state.selected && !deleting && !leaving) || secret || codes)"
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
