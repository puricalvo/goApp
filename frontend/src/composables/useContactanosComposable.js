
export function useContactanosComposable(){

  let sendData = async( body) => {

    try {
      let respuesta = await fetch(`${import.meta.env.VITE_API_URL}/contactanos`,{
        method:'POST',
        body: JSON.stringify(body),
        headers:{'content-type':'application/json'}
      });
      if(respuesta.status == 200){
        alert("Tú mensaje se envío exitosamente. Pronto nos pondremos en contacto contigo!!");
        window.location = location.href;
      }

    } catch (error) {
      console.log(error);
      throw new Error("Error de envío");

    }
  };
  return{
    sendData
  }
}
