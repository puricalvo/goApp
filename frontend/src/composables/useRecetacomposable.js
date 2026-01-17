import { readonly, ref } from "vue";

export function useRecetaComposable(slug){
    let dato = ref([]);
    let error = ref(null);


    let getDatos = async(slug)=>{
      try {
        let respuesta = await fetch(`${import.meta.env.VITE_API_URL}/recetas-helpers/slug/${slug}`, {
        headers:{
          'content-type':'application/js'}});
          if(respuesta.status == 404){

            window.location="/error";
          }
          dato.value = await respuesta.json();
      } catch (err) {
        error.value=err;
      }
    }

    getDatos(slug);

      return{
        dato:readonly(dato),
        error:readonly(error)
      }
}
