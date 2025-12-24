<script setup>
import { ref, onMounted } from "vue";

const msg = ref("Loading...");

onMounted(async () => {
  try {
    const res = await fetch("/api/hello");
    const json = await res.json();
    msg.value = json.data;
  } catch (e) {
    msg.value = "Failed to reach backend: " + String(e);
  }
});
</script>

<template>
  <main style="padding: 24px; font-family: system-ui;">
    <h1>Indie Web</h1>
    <p>Backend says: {{ msg }}</p>
  </main>
</template>
