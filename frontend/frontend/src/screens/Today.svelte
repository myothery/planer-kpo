<script>
  import { onMount } from 'svelte'
  import { Today, SetTaskDone, SetAssignmentStatus } from '../lib/api'
  import { cap, formatDay, priorityLabel, repeatLabel, deadlineText, safeColor, errorText } from '../lib/format'

  let data = null
  let error = ''

  async function reload() {
    try {
      data = await Today()
      error = ''
    } catch (e) {
      error = errorText(e)
    }
  }

  onMount(reload)

  async function toggle(task) {
    try {
      await SetTaskDone(task.id, task.onDate, !task.done)
      await reload()
    } catch (e) {
      error = errorText(e)
    }
  }

  async function finish(item) {
    try {
      await SetAssignmentStatus(item.id, 'done')
      await reload()
    } catch (e) {
      error = errorText(e)
    }
  }
</script>

<section class="page">
  {#if !data}
    <p class="muted">Загрузка…</p>
  {:else}
    <h1>{cap(data.weekday)}, {formatDay(data.date, true)}</h1>
    {#if data.holiday}
      <p class="note">{data.holiday}</p>
    {:else if data.weekend}
      <p class="note">Выходной</p>
    {/if}

    {#if error}<p class="error" role="alert">{error}</p>{/if}

    <h2>Задачи на сегодня</h2>
    {#if data.tasks.length === 0}
      <p class="empty">На сегодня задач нет.</p>
    {:else}
      <ul>
        {#each data.tasks as task (task.id)}
          <li class="row">
            <input
              class="check"
              type="checkbox"
              checked={task.done}
              aria-label="Готово: {task.title}"
              on:change={() => toggle(task)}
            />
            <span class="time">{task.dueTime || '—'}</span>
            <span class="title">{task.title}</span>
            <span class="tag">{priorityLabel[task.priority]}</span>
            <span class="tag">{task.recurrence === 'none' ? '' : repeatLabel[task.recurrence]}</span>
          </li>
        {/each}
      </ul>
    {/if}

    <h2>Учёба: срок в ближайшие 3 дня</h2>
    {#if data.assignments.length === 0}
      <p class="empty">Ближайших дедлайнов нет.</p>
    {:else}
      {#each data.assignments as item (item.id)}
        <article class="hw">
          <div class="top">
            <i class="dot" style="background:{safeColor(item.subjectColor)}"></i>
            <span class="muted">{item.subjectName}</span>
          </div>
          <strong>{item.title}</strong>
          <p class="meta" class:overdue={item.overdue}>
            {deadlineText(item)} · {priorityLabel[item.priority]}
            {#if item.status === 'in_progress'} · в работе{/if}
          </p>
          <div class="tools">
            <button class="btn primary" type="button" on:click={() => finish(item)}>Готово</button>
          </div>
        </article>
      {/each}
    {/if}
  {/if}
</section>
