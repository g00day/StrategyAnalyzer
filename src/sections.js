import OverviewPage from './pages/OverviewPage.vue'
import PerformancePage from './pages/PerformancePage.vue'
import RiskPage from './pages/RiskPage.vue'
import MonteCarloPage from './pages/MonteCarloPage.vue'
import TelemetryPage from './pages/TelemetryPage.vue'

export const sections = [
  { page: 2, endpoint: 'overview', title: 'Обзор', component: OverviewPage },
  {
    page: 3,
    endpoint: 'yield',
    title: 'Аналитика и доходность',
    component: PerformancePage,
  },
  {
    page: 4,
    endpoint: 'risks',
    title: 'Риски и волатильность',
    component: RiskPage,
  },
  {
    page: 5,
    endpoint: 'monte-karlo',
    title: 'Монте-Карло',
    component: MonteCarloPage,
  },
  {
    page: 6,
    endpoint: 'telemetry',
    title: 'Подключение к API и телеметрия',
    component: TelemetryPage,
  },
]
