import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      component: () => import('../layouts/PublicLayout.vue'),
      children: [
        { path: '', name: 'Home', component: () => import('../views/public/Home.vue') },
        { path: 'albums/:id', name: 'AlbumView', component: () => import('../views/public/AlbumView.vue') },
      ],
    },
    {
      path: '/login',
      component: () => import('../views/auth/Login.vue'),
    },
    {
      path: '/register',
      component: () => import('../views/auth/Register.vue'),
    },
    {
      path: '/dashboard',
      component: () => import('../layouts/AdminLayout.vue'),
      meta: { requiresAuth: true },
      children: [
        { path: '', name: 'Dashboard', component: () => import('../views/admin/Dashboard.vue') },
        { path: 'albums', name: 'AlbumList', component: () => import('../views/admin/AlbumList.vue') },
        { path: 'albums/create', name: 'AlbumCreate', component: () => import('../views/admin/AlbumCreate.vue') },
        { path: 'albums/:id/edit', name: 'AlbumEdit', component: () => import('../views/admin/AlbumEdit.vue') },
        { path: 'albums/:id/photos', name: 'AlbumPhotos', component: () => import('../views/admin/AlbumPhotos.vue') },
        { path: 'family', name: 'FamilyManage', component: () => import('../views/admin/FamilyManage.vue') },
      ],
    },
  ],
})

router.beforeEach((to, _, next) => {
  const auth = useAuthStore()
  if (to.meta.requiresAuth && !auth.isLoggedIn) {
    next('/login')
  } else {
    next()
  }
})

export default router
