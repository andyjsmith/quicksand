<script setup lang="ts">

</script>

<template>
  <h1 class="mb-8 text-center text-4xl">Quicksand</h1>

  <div class="flex gap-8 flex-wrap tile-buttons">
    <RouterLink to="/deployments" class="grow">
      <Card>
        <template #title>Active Deployments</template>
        <template #subtitle>Your total number of running virtual machines</template>
        <template #content>
          <div class="mt-2">
            <strong class="text-4xl">3</strong>
          </div>
        </template>
      </Card>
    </RouterLink>

    <RouterLink to="/templates" class="grow">
      <Card>
        <template #title>Templates</template>
        <template #subtitle>Number of templates available to choose from</template>
        <template #content>
          <div class="mt-2">
            <strong class="text-4xl">12</strong>
          </div>
        </template>
      </Card>
    </RouterLink>
  </div>
</template>

<style scoped>
.tile-buttons a:hover {
  text-decoration: none;
}

.tile-buttons a:hover .p-card, .tile-buttons a:focus .p-card {
  background-color: var(--p-highlight-background);
}
</style>