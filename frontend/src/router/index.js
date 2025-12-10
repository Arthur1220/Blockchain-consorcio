import { createRouter, createWebHistory } from 'vue-router';
import ExtractView from '../views/ExtractView.vue'; 
import HomeView from '../views/HomeView.vue';
import DashboardView from '../views/DashboardView.vue';

const routes = [
  { 
    path: '/', 
    name: 'Home', 
    component: HomeView
  },
  { 
    path: '/dashboard', 
    name: 'Dashboard', 
    component: DashboardView 
  },
  {
    path: '/extract',
    name: 'Extract',
    component: ExtractView,
  },
];

const router = createRouter({
  history: createWebHistory(),
  routes,
});

// Guarda de Rota: Se não tiver ID no storage, chuta pro Login
router.beforeEach((to, from, next) => {
  const publicPages = ['/'];
  const authRequired = !publicPages.includes(to.path);
  const loggedIn = localStorage.getItem('user_id');

  if (authRequired && !loggedIn) {
    next('/');
  } else {
    next();
  }
});

export default router;