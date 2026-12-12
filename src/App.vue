<script setup>
import { computed, ref } from 'vue'
import AppHeader from './components/AppHeader.vue'
import StrategyDialog from './components/StrategyDialog.vue'
import StrategyHeading from './components/StrategyHeading.vue'
import StrategySidebar from './components/StrategySidebar.vue'
import DashboardLayout from './layouts/DashboardLayout.vue'
import AccountLayout from './layouts/AccountLayout.vue'
import AccountPage from './pages/AccountPage.vue'
import { useWorkspace } from './composables/useWorkspace.js'
import { sections } from './sections.js'
import { useSession } from './composables/useSession.js'

const { bots, selected, bot, page, authMode, go, toggle, create, update } =
  useWorkspace()
const { account, signedIn, signOut } = useSession()
const section = computed(() =>
  sections.find((item) => item.page === page.value),
)
const dialog = ref(null)
</script>

<template>
  <AppHeader :auth-mode="authMode" :account="account" @sign-out="signOut" />
  <AccountLayout v-if="authMode">
    <AccountPage :key="authMode" :mode="authMode" @signed-in="signedIn" />
  </AccountLayout>
  <DashboardLayout v-else>
    <template #sidebar>
      <StrategySidebar
        :bots="bots"
        :selected="selected"
        :page="page"
        :sections="sections"
        @toggle="toggle"
        @navigate="go"
        @create="dialog.show('create')"
      />
    </template>
    <div v-if="page < 2" class="empty">
      <h1>Создайте первую стратегию</h1>
      <button class="primary" @click="dialog.show('create')">
        Создать стратегию
      </button>
    </div>
    <template v-else>
      <StrategyHeading
        :title="page === 2 ? bot.name : section.title"
        :overview="page === 2"
        :state="bot.state"
      />
      <component
        :is="section.component"
        :key="selected + ':' + page"
        :bot="bot"
        v-on="
          page === 6
            ? { update, stop: () => dialog.show('stop') }
            : page >= 4
              ? { update }
              : {}
        "
      />
    </template>
  </DashboardLayout>
  <StrategyDialog
    ref="dialog"
    :bot="bot"
    @create="create"
    @stop="update({ state: 'KILLED' })"
  />
</template>
