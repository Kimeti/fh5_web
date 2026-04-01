import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const router = createRouter({
    history: createWebHistory(),
    routes: [
        // Front-end (上号器)
        {
            path: '/',
            component: () => import('../views/front/Layout.vue'),
            children: [
                { path: '', name: 'Home', component: () => import('../views/front/Home.vue') },
                { path: 'status/:id', name: 'TaskStatus', component: () => import('../views/front/TaskStatus.vue') },
            ],
        },
        // Admin
        {
            path: '/admin/login',
            name: 'AdminLogin',
            component: () => import('../views/admin/Login.vue'),
        },
        {
            path: '/admin',
            component: () => import('../views/admin/Layout.vue'),
            meta: { requiresAuth: true },
            children: [
                { path: '', redirect: '/admin/cards' },
                { path: 'cards', name: 'CardManage', component: () => import('../views/admin/CardManage.vue') },
                { path: 'card-types', name: 'CardTypeManage', component: () => import('../views/admin/CardTypeManage.vue') },
                { path: 'devices', name: 'DeviceManage', component: () => import('../views/admin/DeviceManage.vue') },
                { path: 'tasks', name: 'TaskManage', component: () => import('../views/admin/TaskManage.vue') },
            ],
        },
    ],
})

router.beforeEach((to, _from, next) => {
    const auth = useAuthStore()
    if (to.matched.some(r => r.meta.requiresAuth) && !auth.token) {
        next({ name: 'AdminLogin' })
    } else {
        next()
    }
})

export default router
