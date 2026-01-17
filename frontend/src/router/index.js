import { createRouter, createWebHistory } from 'vue-router'
import HomeView from '../views/HomeView.vue'
import SobreNosotros from '@/views/SobreNosotros.vue'
import Error404 from '@/views/Error404.vue'
import Recetas from '@/views/Recetas.vue'
import RecetasDetalle from '@/views/RecetasDetalle.vue'
import RecetasBuscador from '@/views/RecetasBuscador.vue'
import Contactanos from '@/views/Contactanos.vue'
import Registro from '@/views/Registro.vue'
import Login from '@/views/Login.vue'
import Panel from '@/views/Panel.vue'
import { useAuthStore } from '@/stores/authStore'
import PanelEditar from '@/views/PanelEditar.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'home',
      component: HomeView,
    },
    {
      path: '/sobre-nosotros',
      name:'sobreNosotros',
      component: SobreNosotros,
    },
    {
      path: '/recetas',
      name:'recetasPage',
      component: Recetas,
    },
    {
      path: '/recetas/buscador',
      component: RecetasBuscador,
    },
    {
      path:'/contactanos',
      name:'contactanosPage',
      component: Contactanos,
    },
    {
      path: '/recetas/detalle/:slug?',
      name:'recetasDetalle',
      component: RecetasDetalle,
    },
    {
      path:'/registro',
      name:'registroPage',
      component: Registro
    },
    {
      path:'/login',
      name:'loginPage',
      component: Login
    },
    {
      path:'/panel',
      name:'panelPage',
      component: Panel,
       meta:{
        secure:true, // tiene que tener la coma si no no funciona
      }
    },
    {
      path:'/panel/editar/:id',
      name:'panel_editar',
      component:PanelEditar,
       meta:{
        secure:true, // tiene que tener la coma si no no funciona
      }
    },
    {
      path:'/:pathMatch(.*)*', // esta ruta es para todas las rutas y tiene que ser la ultima declarada
      component: Error404,
    }
  ],
})

//guards  tambien se puede poner en el beforeEach((to, from)={});
router.beforeEach((to)=>
{
  let store = useAuthStore();
  if(to.meta.secure)
  {
    //console.log("logueado | página="+to.fullPath);
    store.estasLogueado();
  }
});

export default router
