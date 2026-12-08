<script>
  // The light: a form of moving light behind the page (layer), or as a small
  // moving preview in the settings (box). Over a picture (overlay) it has no
  // ground of its own and shines onto the picture; else it lies on the
  // theme's background colour.
  import '../ambient.css';
  import { liveStyleString } from './live.js';
  import { slowMotion } from './slowMotion.js';

  let { live, mode = 'dark', box = false, overlay = false } = $props();
</script>

<!-- slowMotion: the light moves at a few frames a second (see slowMotion.js). -->
<div class={box ? 'amb-box' : 'amb-layer'} class:amb-over={overlay} class:amb-still={live.speed === 0} style={liveStyleString(live, mode)} aria-hidden="true" use:slowMotion>
  <div class="amb-scene">
    {#if live.style === 'orbs'}
      <i class="orb o1"></i><i class="orb o2"></i><i class="orb o3"></i><i class="orb o4"></i><i class="orb o5"></i>
    {:else if live.style === 'aurora'}
      <i class="ribbon r1"></i><i class="ribbon r2"></i><i class="ribbon r3"></i><i class="orb o1 dim"></i>
    {:else if live.style === 'waves'}
      <i class="orb o2 dim"></i><i class="wave w1"></i><i class="wave w2"></i><i class="wave w3"></i>
    {:else if live.style === 'rays'}
      <i class="orb o1 dim"></i><i class="rays ra1"></i><i class="rays ra2"></i><i class="glow"></i>
    {:else if live.style === 'mesh'}
      <i class="mesh m1"></i><i class="mesh m2"></i>
    {:else if live.style === 'geo'}
      <i class="orb o3 dim"></i><i class="shape s1"></i><i class="shape s2"></i><i class="shape s3"></i><i class="shape s4"></i>
    {/if}
  </div>
  <div class="amb-pattern pat-{live.pattern}"></div>
</div>
