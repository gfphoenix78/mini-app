import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/login',
      name: 'Login',
      component: () => import('@/views/Login.vue'),
      meta: { requiresAuth: false }
    },
    {
      path: '/',
      component: () => import('@/components/Layout.vue'),
      meta: { requiresAuth: true },
      children: [
        {
          path: '',
          redirect: '/dashboard'
        },
        {
          path: 'dashboard',
          name: 'Dashboard',
          component: () => import('@/views/Dashboard.vue')
        },
        {
          path: 'members',
          name: 'Members',
          component: () => import('@/views/Members.vue')
        },
        {
          path: 'members/:id',
          name: 'MemberDetail',
          component: () => import('@/views/MemberDetail.vue')
        },
        {
          path: 'announcements',
          name: 'Announcements',
          component: () => import('@/views/Announcements.vue')
        },
        {
          path: 'friendships',
          name: 'Friendships',
          component: () => import('@/views/Friendships.vue')
        },
        {
          path: 'messages',
          name: 'Messages',
          component: () => import('@/views/Messages.vue')
        }
      ]
    }
  ]
})

router.beforeEach((to, _from, next) => {
  const authStore = useAuthStore()

  if (to.meta.requiresAuth !== false && !authStore.isLoggedIn) {
    next('/login')
  } else if (to.path === '/login' && authStore.isLoggedIn) {
    next('/dashboard')
  } else {
    next()
  }
})

export default router
