<script setup>
import Shell from "@ui/Shell.vue";
import routes from "@/router/routes";
</script>
<template>
  <Shell :routes="routes"><slot /></Shell>
</template>
