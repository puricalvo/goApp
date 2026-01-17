import { useAuthStore } from "@/stores/authStore";
import axios from "axios";

export function registroComposable(){

    let sendData = async(body)=>{
      axios.post(`${import.meta.env.VITE_API_URL}/seguridad/registro`, body, {
        headers:{'content-type':'application/json'}
      })
      .then(()=>{
        alert("Te has registrado exirosamente!!\nTe hemos enviado un mail al correo que nos indicaste para activar tu cuenta");
      })
      .catch((err)=>{
        console.log(err)
        alert("Ocurrio un error inesperado");
         window.location = location.href;
      });
    };

    return{
      sendData
    }
}

export function loginComposable(){
  let sendData = async(body)=>{
      axios.post(`${import.meta.env.VITE_API_URL}/seguridad/login`, body, {
        headers:{'content-type':'application/json'}
      })
      .then((response)=>{
        let store = useAuthStore();
        store.iniciarSesion(response.data);
        window.location = "/panel";
      })
      .catch((err)=>{
        console.log(err)
        alert("Ocurrio un error inesperado");
         window.location = location.href;
      });
    };
    return{
      sendData
    }
}
