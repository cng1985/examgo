<script setup>
import { X } from "lucide-vue-next";
defineProps(["title"]);
defineEmits(["close"]);
</script>
<template>
  <div class="shade" @mousedown.self="$emit('close')">
    <section role="dialog" aria-modal="true" :aria-label="title" class="dialog">
      <div class="line">
        <h2>{{ title }}</h2>
        <button title="关闭" @click="$emit('close')"><X /></button>
      </div>
      <slot />
    </section>
  </div>
</template>
