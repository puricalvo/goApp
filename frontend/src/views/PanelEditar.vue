<script setup>
import Footer from '@/components/Footer.vue';
import Header from '@/components/Header.vue';
import { Form } from 'vee-validate';
import { onMounted, ref } from 'vue';
import { useRoute } from 'vue-router';

let route = useRoute();
let datos = ref({});

onMounted(async () => {
  let respuesta = await fetch(`${import.meta.env.VITE_API_URL}/recetas/${route.params.id}`, {
    headers: {
      'content-type': 'application/jason'
    }
  });
  if (respuesta.status != 200) {
    window.location = "/error";
  }
  datos.value = await respuesta.json();
});

let boton = ref('block');
let preloader = ref('none');
let enviar = async () => {
  boton.value = "none";
  preloader.value = "block";
  let file = document.querySelector("input[type=file]").files[0];
  let formData = new FormData();
  formData.append('foto', file);
  formData.append('receta_id', route.params.id);
  try {
    let resp = await fetch(`${import.meta.env.VITE_API_URL}/recetas-helpers/foto`, {
      method: 'POST',
      body: formData,
      headers: {}
    });
    if (resp.status == 200) {
      alert("Se modificó el registro exitosamente");
      window.location = location.href;
    }
  } catch (error) {
    alert("Ocurrió un error inesperado" + error);
    window.location = location.href;
  }

}

</script>

<template>
  <Header />

  <div class="breadcumb-area bg-img bg-overlay" style="background-image: url(img/bg-img/breadcumb3.jpg)">
    <div class="container h-100">
      <div class="row h-100 align-items-center">
        <div class="col-12">
          <div class="breadcumb-text text-center">
            <h2>Editar foto Recetas: {{ datos?.nombre }}</h2>
          </div>
        </div>
      </div>
    </div>
  </div>

  <section class="top-catagory-area section-padding-80-0">
    <div class="container">

    </div>
  </section>
  <section class="best-receipe-area">
    <div class="container">
      <div class="row">
        <div class="col-12">
          <div class="section-heading">
            <nav aria-label="breadcrumb">
              <ol class="breadcrumb">
                <li class="breadcrumb-item"><router-link to="/panel">Panel</router-link></li>
                <li class="breadcrumb-item active" aria-current="page">Editar foto Recetas: {{ datos?.nombre }}</li>
              </ol>
            </nav>
            <h3>Editar foto Recetas: {{ datos?.nombre }}</h3>
          </div>
        </div>
      </div>

      <div class="row">

        <div class="col-8">
          <div class="contact-form-area">
            <Form @submit="enviar()">
              <div class="row">
                <div class="col-12 col-lg-12">
                  <img :src="datos?.foto" style="width: 200px;">
                </div>
                <div class="col-12 col-lg-12">
                  <input type="file" name="foto" id="file" class="form-control" />
                </div>

                <div class="col-12 text-center" :style="'display:' + boton">
                  <button class="btn delicious-btn mt-30" type="submit" title="Enviar">
                    Enviar
                  </button>
                </div>
                <div class="col-12 text-center" :style="'display:' + preloader">
                  <img src="/img/img/load.gif" />
                </div>
              </div>
            </Form>
          </div>
        </div>


      </div>
    </div>
  </section>
  <Footer />
</template>
