<template>
  <div class="account-wrap">
    <main class="account"><slot /></main>
  </div>
</template>
<style scoped>
.account-wrap {
  display: grid;
  place-items: center;
  min-height: calc(100vh - 60px);
  padding: 24px 16px 70px;
}
.account {
  width: min(100%, 420px);
  padding: 32px;
}
</style>
