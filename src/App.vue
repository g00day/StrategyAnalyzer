<script setup>
import { computed, ref } from 'vue'
import AppHeader from './components/AppHeader.vue'
import StrategyDialog from './components/StrategyDialog.vue'
import StrategySidebar from './components/StrategySidebar.vue'
import AccountLayout from './layouts/AccountLayout.vue'
import DashboardLayout from './layouts/DashboardLayout.vue'
import AccountPage from './pages/AccountPage.vue'
import StrategyPage from './pages/StrategyPage.vue'
import { sections } from './sections'
import { provideRiskStream } from './composables/useRiskStream'
import { useWorkspace } from './composables/useWorkspace'
import { session, signOut } from './services/api'
const {
  authMode,
  bots,
  bot,
  selected,
  page,
  go,
  created,
  loading,
  error,
  refresh,
} = useWorkspace()
const section = computed(() =>
  sections.find((item) => item.page === page.value),
)
const dialog = ref(null)
provideRiskStream(computed(() => (authMode.value ? null : bot.value?.id)))
</script>
<template>
  <AppHeader
    :account="session?.login"
    :auth-mode="authMode"
    @sign-out="signOut"
  />
  <AccountLayout v-if="authMode"
    ><AccountPage :key="authMode" :mode="authMode"
  /></AccountLayout>
  <DashboardLayout v-else>
    <template #sidebar
      ><StrategySidebar
        :bots="bots"
        :selected="selected"
        :page="page"
        :sections="sections"
        @toggle="(i) => (bots[i].open = !bots[i].open)"
        @navigate="go"
        @create="dialog.show()"
    /></template>
    <div v-if="loading" class="empty">Загружаем стратегии…</div>
    <div v-else-if="error" class="empty">
      <p role="alert">{{ error }}</p>
      <button class="secondary" @click="refresh">Повторить</button>
    </div>
    <div v-else-if="!bot" class="empty">
      <h1>Создайте первую стратегию</h1>
      <button class="primary" @click="dialog.show()">Создать стратегию</button>
    </div>
    <StrategyPage
      v-else
      :key="bot.id + ':' + page"
      :bot="bot"
      :section="section"
      @deleted="created()"
      @sync="(fields) => Object.assign(bot, fields)"
    />
  </DashboardLayout>
  <StrategyDialog v-if="!authMode" ref="dialog" @created="created" />
</template>
