import { readonly, ref } from "vue";
import { useRoute } from "vue-router";


//npm i vee-validate --save
//npm i @vee-validate/yup
export function useRecetasComposables(){
  let datos = ref([]);
  let categorias = ref([]);
  let error = ref(null);

  let getDatos= async() =>{
        let route = useRoute();
        let url;
        if(route.query.categoria_id)
        {
            url=`${import.meta.env.VITE_API_URL}/recetas-helpers/buscador?categoria_id=${route.query.categoria_id}&search=${route.query.search}`;
        }else
        {
            url=`${import.meta.env.VITE_API_URL}/recetas`;
        }
        try {
            const res = await fetch(url, { headers: { 'content-type': 'application-json' } });
            datos.value = await res.json();
        } catch (err) {
            error.value = err;
        }
  };
/*
   let getDatos= async() =>{
    try {
      let respuesta = await fetch(`${import.meta.env.VITE_API_URL}/recetas`, {
    headers:{
      'content-type':'application/js'}});
    datos.value = await respuesta.json()

    } catch (err) {
      error.value = err;
    }
  };
*/
   let getCategorias= async() =>{
    try {
      let respuesta = await fetch(`${import.meta.env.VITE_API_URL}/categorias`, {
    headers:{
      'content-type':'application/js'}});
    categorias.value = await respuesta.json()

    } catch (err) {
      error.value = err;
    }
  };

  getDatos();
  getCategorias();

  return{
    datos:readonly(datos),
    categorias:readonly(categorias),
    error:readonly(error)
  }
}
