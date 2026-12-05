<!-- An alarm bell, drawn as a thin outline in the text colour on a 16-unit
     grid, to match CogIcon. The attributes are defaults; CSS where it's used
     can override them (e.g. its size). -->
<template>
  <svg
    viewBox="0 0 16 16"
    width="14"
    height="14"
    fill="none"
    stroke="currentColor"
    stroke-width="1"
    stroke-linejoin="round"
    aria-hidden="true"
  >
    <!-- The bell, with its flared rim. -->
    <path d="M4 11.5V7.5a4 4 0 0 1 8 0v4l1.5 1.5h-11Z" />
    <!-- The clapper below the rim, and the loop on top. -->
    <path d="M6.5 13a1.5 1.5 0 0 0 3 0" />
    <path d="M8 1.5v2" />
  </svg>
</template>
