<script>
  import { createEventDispatcher } from 'svelte'
  import { formatMonth } from '../lib/format'

  export let today = ''
  export let selected = ''
  export let holidays = []
  export let marks = []

  const dispatch = createEventDispatcher()
  const heads = [
    { label: 'Пн', weekend: false },
    { label: 'Вт', weekend: false },
    { label: 'Ср', weekend: false },
    { label: 'Чт', weekend: false },
    { label: 'Пт', weekend: false },
    { label: 'Сб', weekend: true },
    { label: 'Вс', weekend: true },
  ]

  let year = 0
  let month = 0
  let shown = ''
  let followed = ''

  function pad(n) {
    return String(n).padStart(2, '0')
  }

  function iso(y, m, d) {
    return `${y}-${pad(m + 1)}-${pad(d)}`
  }

  function setMonth(y, m) {
    year = y
    month = m
    const last = new Date(y, m + 1, 0).getDate()
    dispatch('range', { from: iso(y, m, 1), to: iso(y, m, last) })
  }

  function shift(delta) {
    const d = new Date(year, month + delta, 1)
    shown = `${d.getFullYear()}-${d.getMonth() + 1}`
    setMonth(d.getFullYear(), d.getMonth())
  }

  function weekendOf(isoDate) {
    const [y, m, d] = isoDate.split('-').map(Number)
    const wd = new Date(y, m - 1, d).getDay()
    return wd === 0 || wd === 6
  }

  $: if (selected && selected !== followed) {
    followed = selected
    const [y, m] = selected.split('-').map(Number)
    const key = `${y}-${m}`
    if (shown !== key) {
      shown = key
      setMonth(y, m - 1)
    }
  }

  $: holidayMap = Object.fromEntries((holidays || []).map((h) => [h.date, h.name]))
  $: markSet = new Set(marks || [])
  $: stamp = year ? `${year}-${pad(month + 1)}` : ''
  $: monthTitle = stamp ? formatMonth(stamp) : ''
  $: monthHolidays = (holidays || [])
    .filter((h) => h.date.startsWith(stamp))
    .slice()
    .sort((a, b) => a.date.localeCompare(b.date))
  $: selectedHoliday = holidayMap[selected] || ''
  $: selectedWeekend = selected ? weekendOf(selected) : false

  $: cells = year ? buildCells(year, month, holidayMap, markSet) : []

  function buildCells(y, m, holidaysByDate, marked) {
    const offset = (new Date(y, m, 1).getDay() + 6) % 7
    const days = new Date(y, m + 1, 0).getDate()
    const out = Array(offset).fill(null)
    for (let d = 1; d <= days; d++) {
      const id = iso(y, m, d)
      out.push({
        id,
        d,
        weekend: weekendOf(id),
        holiday: holidaysByDate[id] || '',
        marked: marked.has(id),
      })
    }
    return out
  }
</script>

<div class="cal">
  <div class="cal-head">
    <button class="iconbtn" type="button" aria-label="Предыдущий месяц" on:click={() => shift(-1)}>‹</button>
    <strong>{monthTitle}</strong>
    <button class="iconbtn" type="button" aria-label="Следующий месяц" on:click={() => shift(1)}>›</button>
  </div>
  <div class="dow">
    {#each heads as head}
      <span class:we={head.weekend}>{head.label}</span>
    {/each}
  </div>
  <div class="grid">
    {#each cells as cell}
      {#if cell}
        <button
          type="button"
          class="day"
          class:weekend={cell.weekend}
          class:holiday={!!cell.holiday}
          class:today={cell.id === today}
          class:selected={cell.id === selected}
          aria-pressed={cell.id === selected}
          title={cell.holiday || (cell.weekend ? 'Выходной' : '')}
          on:click={() => dispatch('select', cell.id)}
        >
          {cell.d}
          {#if cell.marked || cell.holiday}<i></i>{/if}
        </button>
      {:else}
        <span></span>
      {/if}
    {/each}
  </div>
  {#if selectedHoliday || selectedWeekend}
    <p class="caption">{selectedHoliday || 'Выходной'}</p>
  {/if}
  <div class="holidays">
    <h2>Праздники месяца</h2>
    {#if monthHolidays.length === 0}
      <p class="muted">В этом месяце праздников нет.</p>
    {:else}
      <ul>
        {#each monthHolidays as h}
          <li><span>{Number(h.date.slice(8))}</span> {h.name}</li>
        {/each}
      </ul>
    {/if}
  </div>
</div>
