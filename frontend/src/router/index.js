import { createRouter, createWebHistory } from 'vue-router'
import MovieList from '../views/MovieList.vue'

export default createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', component: MovieList },
    { path: '/movie/:slug', component: () => import('../views/MovieDetail.vue') },
    { path: '/discover', component: () => import('../views/Discover.vue') },
    { path: '/person/:key?', component: () => import('../views/Person.vue') },
  ],
})
