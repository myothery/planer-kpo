<script>
  import { onMount } from 'svelte'
  import { Info } from './lib/api'
  import { errorText } from './lib/format'
  import Today from './screens/Today.svelte'
  import Tasks from './screens/Tasks.svelte'
  import Study from './screens/Study.svelte'
  import Finance from './screens/Finance.svelte'

  const items = [
    { id: 'today', label: 'Сегодня' },
    { id: 'tasks', label: 'Задачи' },
    { id: 'study', label: 'Учёба' },
    { id: 'finance', label: 'Финансы' },
  ]

  let screen = 'today'
  let today = ''
  let error = ''

  onMount(async () => {
    try {
      const info = await Info()
      today = info.today
    } catch (e) {
      error = errorText(e)
    }
  })
</script>

<div class="app">
  <nav class="nav" aria-label="Разделы">
    <div class="nav-track">
      {#each items as item}
        <button
          class="item"
          class:active={screen === item.id}
          aria-current={screen === item.id ? 'page' : undefined}
          on:click={() => (screen = item.id)}
        >
          {item.label}
        </button>
      {/each}
    </div>
  </nav>

  <main class="main">
    {#if error}
      <p class="error" role="alert">{error}</p>
    {:else if !today}
      <p class="muted">Загрузка…</p>
    {:else if screen === 'today'}
      <Today />
    {:else if screen === 'tasks'}
      <Tasks {today} />
    {:else if screen === 'study'}
      <Study />
    {:else}
      <Finance {today} />
    {/if}
  </main>
</div>
