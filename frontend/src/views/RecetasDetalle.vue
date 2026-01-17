<script setup>
import Header from '@/components/Header.vue';
import Footer from '@/components/Footer.vue';
import { useRecetaComposable } from '@/composables/useRecetacomposable';
import { useRoute } from 'vue-router';
import { watchEffect } from 'vue';


/*
Si tienes este error: Uncaught (in promise) TypeError: $setup.dato.nombre is undefined
agrégale ? delante de dato.
 */

let route = useRoute();
const { dato: dato, error: error } = useRecetaComposable(route.params.slug);
watchEffect(() => {
  if (error.value) {
    window.location = "/error";
  }
});
</script>
<template>
  <Header />
  <div class="breadcumb-area bg-img bg-overlay" style="background-image: url(/img/bg-img/breadcumb4.jpg)">
    <div class="container h-100">
      <div class="row h-100 align-items-center">
        <div class="col-12">
          <div class="breadcumb-text text-center">
            <h2>{{ dato?.nombre }}</h2>
          </div>
        </div>
      </div>
    </div>
  </div>

  <div class="receipe-post-area section-padding-80">


    <div class="container">
      <div class="row">
        <div class="col-12">
          <img :src="dato?.foto" :alt="dato?.nombre" class="foto-detalle" />
        </div>
      </div>
    </div>

    <div class="receipe-content-area">
      <div class="container">

        <div class="row">
          <div class="col-12 col-md-8">
            <div class="receipe-headline my-5">
              <span>{{ dato?.fecha }}</span>
              <h2>{{ dato?.nombre }}</h2>
              <div class="receipe-duration">
                <h6>Tiempo : {{ dato?.tiempo }}</h6>
                <h6>Categoría: {{ dato?.categoria }}</h6>
                <h6>Creada por: {{ dato?.usuario }}</h6>
              </div>
            </div>
          </div>


        </div>

        <div class="row">
          <div class="col-12 col-lg-12">
            <div class="single-preparation-step d-flex">

              <p> {{ dato?.descripcion }} </p>
            </div>

          </div>

        </div>


      </div>
    </div>
  </div>
  <Footer />
</template>
