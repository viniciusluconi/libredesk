<script setup>
const props = defineProps({
  class: { type: null, required: false }
})
</script>

<template>
  <nav :aria-label="$t('globals.terms.breadcrumb')" :class="props.class">
    <slot />
  </nav>
</template>
