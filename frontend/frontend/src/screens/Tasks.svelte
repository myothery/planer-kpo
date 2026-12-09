<script>
  import { Holidays, ListTasks, SaveTask, DeleteTask, SetTaskDone, TaskMarks } from '../lib/api'
  import { formatDay, priorityLabel, repeatLabel, errorText } from '../lib/format'
  import Calendar from '../components/Calendar.svelte'

  export let today

  let selected = today
  let holidays = []
  let marks = []
  let tasks = []
  let form = null
  let error = ''
  let loading = true
  let saving = false
  let ticket = 0

  Holidays().then((rows) => (holidays = rows)).catch((e) => (error = errorText(e)))

  async function loadTasks(date) {
    const mine = ++ticket
    loading = true
    try {
      const rows = await ListTasks(date)
      if (mine !== ticket) return
      tasks = rows
      error = ''
    } catch (e) {
      if (mine === ticket) error = errorText(e)
    } finally {
      if (mine === ticket) loading = false
    }
  }

  async function loadMarks(event) {
    try {
      marks = await TaskMarks(event.detail.from, event.detail.to)
    } catch (e) {
      error = errorText(e)
    }
  }

  $: if (selected) loadTasks(selected)

  function blank() {
    form = { id: '', title: '', dueDate: selected, dueTime: '', priority: 'normal', recurrence: 'none' }
  }

  function edit(task) {
    form = {
      id: task.id,
      title: task.title,
      dueDate: task.recurrence === 'none' ? task.onDate : task.dueDate,
      dueTime: task.dueTime,
      priority: task.priority,
      recurrence: task.recurrence,
    }
  }

  async function save() {
    saving = true
    error = ''
    try {
      await SaveTask({ ...form })
      selected = form.dueDate
      form = null
      await loadTasks(selected)
    } catch (e) {
      error = errorText(e)
    } finally {
      saving = false
    }
  }

  async function remove() {
    if (!form.id) return
    saving = true
    try {
      await DeleteTask(form.id)
      form = null
      await loadTasks(selected)
    } catch (e) {
      error = errorText(e)
    } finally {
      saving = false
    }
  }

  async function toggle(task) {
    try {
      await SetTaskDone(task.id, task.onDate, !task.done)
      await loadTasks(selected)
    } catch (e) {
      error = errorText(e)
    }
  }

</script>

<section class="page wide">
  <h1>Задачи</h1>
  {#if error}<p class="error" role="alert">{error}</p>{/if}

  <div class="split">
    <Calendar
      {today}
      {selected}
      {holidays}
      {marks}
      on:select={(e) => (selected = e.detail)}
      on:range={loadMarks}
    />

    <div>
      <div class="monthbar">
        <strong>{formatDay(selected, true)}</strong>
        <button class="btn primary" type="button" on:click={blank}>Новая задача</button>
      </div>

      {#if form}
        <form class="form" on:submit|preventDefault={save}>
          <label class="wide">
            Название
            <input bind:value={form.title} required maxlength="200" autocomplete="off" />
          </label>
          <label>
            Дата
            <input type="date" bind:value={form.dueDate} required />
          </label>
          <label>
            Время
            <input type="time" bind:value={form.dueTime} />
          </label>
          <label>
            Приоритет
            <select bind:value={form.priority}>
              <option value="low">Низкий</option>
              <option value="normal">Обычный</option>
              <option value="high">Высокий</option>
            </select>
          </label>
          <label>
            Повтор
            <select bind:value={form.recurrence}>
              <option value="none">Нет</option>
              <option value="daily">Каждый день</option>
              <option value="weekly">Каждую неделю</option>
            </select>
          </label>
          <p class="hint wide">
            {#if form.recurrence === 'none'}
              Смените дату, чтобы перенести задачу на другой день.
            {:else}
              Для повтора это день, с которого серия идёт дальше.
            {/if}
          </p>
          <div class="actions">
            <button class="btn primary" type="submit" disabled={saving}>Сохранить</button>
            {#if form.id}
              <button class="btn danger" type="button" on:click={remove}>Удалить</button>
            {/if}
            <button class="btn quiet" type="button" on:click={() => (form = null)}>Отмена</button>
          </div>
        </form>
      {/if}

      {#if loading}
        <p class="empty">Загрузка…</p>
      {:else if tasks.length === 0}
        <p class="empty">На этот день задач нет.</p>
      {:else}
        <ul>
          {#each tasks as task (task.id)}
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
              <span class="tag {task.priority}">
                {priorityLabel[task.priority]}
                {#if task.recurrence !== 'none'} · {repeatLabel[task.recurrence]}{/if}
              </span>
              <button class="btn quiet" type="button" on:click={() => edit(task)}>Изменить</button>
            </li>
          {/each}
        </ul>
      {/if}
    </div>
  </div>
</section>
