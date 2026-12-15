<template>
  <div class="mx-auto grid min-h-[580px] w-full max-w-[1240px] grid-cols-[minmax(0,.9fr)_minmax(0,1.5fr)] items-center gap-[clamp(30px,6vw,95px)] max-[900px]:max-w-[650px] max-[900px]:grid-cols-1 max-[900px]:gap-10 short-desktop:min-h-0 short-desktop:gap-[clamp(24px,5vw,70px)]">
    <section>
      <img src="/images/group-6.svg" alt="GeoBingo" width="563" height="124"
        class="mb-[60px] h-auto w-[478px] max-w-[calc(100%+50px)] max-[900px]:mb-8 max-[900px]:max-w-[380px] max-[480px]:mb-[26px] max-[480px]:w-full short-desktop:mb-[clamp(12px,3svh,32px)] short-desktop:w-[min(100%,clamp(260px,55svh,440px))]">
      <slot name="menu" />
    </section>
    <slot />
  </div>
</template>
