<template>
  <div aria-busy="true" role="status" class="space-y-5 motion-safe:animate-pulse">
    <span class="sr-only">{{ $t('common.loading') }}</span>
    <div class="h-12 w-44 rounded-xl bg-gray-200 dark:bg-dark-700" />
    <div class="h-20 rounded-2xl bg-gray-200 dark:bg-dark-700" />
    <div class="card space-y-6 p-6">
      <div class="h-10 w-1/2 rounded-lg bg-gray-100 dark:bg-dark-700" />
      <div class="h-20 rounded-lg bg-gray-100 dark:bg-dark-700" />
      <div class="h-8 rounded-lg bg-gray-100 dark:bg-dark-700" />
    </div>
  </div>
</template>
