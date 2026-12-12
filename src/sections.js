import OverviewPage from './pages/OverviewPage.vue'
import PerformancePage from './pages/PerformancePage.vue'
import RiskPage from './pages/RiskPage.vue'
import MonteCarloPage from './pages/MonteCarloPage.vue'
import TelemetryPage from './pages/TelemetryPage.vue'

export const sections = [
  { page: 2, title: 'Обзор', component: OverviewPage },
  { page: 3, title: 'Аналитика и доходность', component: PerformancePage },
  { page: 4, title: 'Риски и волатильность', component: RiskPage },
  { page: 5, title: 'Монте-Карло', component: MonteCarloPage },
  {
    page: 6,
    title: 'Подключение к API и телеметрия',
    component: TelemetryPage,
  },
]
