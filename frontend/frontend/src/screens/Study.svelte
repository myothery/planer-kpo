<script>
  import { onMount } from 'svelte'
  import {
    ListSubjects, SaveSubject, DeleteSubject,
    ListAssignments, SaveAssignment, DeleteAssignment, SetAssignmentStatus,
  } from '../lib/api'
  import { swatches, priorityLabel, statusLabel, deadlineText, safeColor, errorText } from '../lib/format'

  let subjects = []
  let items = []
  let filter = 'all'
  let subjectForm = null
  let form = null
  let error = ''
  let saving = false

  async function reload() {
    try {
      subjects = await ListSubjects()
      items = await ListAssignments(filter)
      error = ''
    } catch (e) {
      error = errorText(e)
    }
  }

  onMount(reload)

  async function choose(next) {
    filter = next
    await reload()
  }

  function newSubject() {
    subjectForm = { id: '', name: '', teacher: '', color: swatches[0] }
  }

  function editSubject(subject) {
    subjectForm = { ...subject }
  }

  async function saveSubject() {
    saving = true
    try {
      await SaveSubject(subjectForm)
      subjectForm = null
      await reload()
    } catch (e) {
      error = errorText(e)
    } finally {
      saving = false
    }
  }

  async function removeSubject() {
    if (!subjectForm?.id) return
    try {
      await DeleteSubject(subjectForm.id)
      subjectForm = null
      await reload()
    } catch (e) {
      error = errorText(e)
    }
  }

  function blank() {
    form = {
      id: '',
      subjectId: subjects[0]?.id || '',
      title: '',
      description: '',
      deadlineDate: '',
      deadlineTime: '',
      priority: 'normal',
      status: 'open',
    }
  }

  function edit(item) {
    form = {
      id: item.id,
      subjectId: item.subjectId,
      title: item.title,
      description: item.description,
      deadlineDate: item.deadlineDate,
      deadlineTime: item.deadlineTime,
      priority: item.priority,
      status: item.status,
    }
  }

  async function save() {
    saving = true
    try {
      await SaveAssignment(form)
      form = null
      await reload()
    } catch (e) {
      error = errorText(e)
    } finally {
      saving = false
    }
  }

  async function remove() {
    if (!form?.id) return
    try {
      await DeleteAssignment(form.id)
      form = null
      await reload()
    } catch (e) {
      error = errorText(e)
    }
  }

  async function setStatus(item, status) {
    try {
      await SetAssignmentStatus(item.id, status)
      await reload()
    } catch (e) {
      error = errorText(e)
    }
  }
</script>

<section class="page wide">
  <h1>Учёба</h1>
  {#if error}<p class="error" role="alert">{error}</p>{/if}

  <div class="split">
    <div>
      <div class="monthbar">
        <h2 style="margin:0">Предметы</h2>
        <button class="btn" type="button" on:click={newSubject}>Добавить</button>
      </div>
      {#if subjectForm}
        <form class="form" style="grid-template-columns: 1fr" on:submit|preventDefault={saveSubject}>
          <label>
            Название
            <input bind:value={subjectForm.name} required maxlength="200" autocomplete="off" />
          </label>
          <label>
            Преподаватель
            <input bind:value={subjectForm.teacher} maxlength="120" autocomplete="off" />
          </label>
          <div class="field">
            Цвет
            <div class="swatches">
              {#each swatches as color}
                <button
                  type="button"
                  class="swatch"
                  class:on={subjectForm.color === color}
                  style="background:{color}"
                  aria-label={color}
                  on:click={() => (subjectForm.color = color)}
                ></button>
              {/each}
            </div>
          </div>
          <div class="actions">
            <button class="btn primary" type="submit" disabled={saving}>Сохранить</button>
            {#if subjectForm.id}
              <button class="btn danger" type="button" on:click={removeSubject}>Удалить</button>
            {/if}
            <button class="btn quiet" type="button" on:click={() => (subjectForm = null)}>Отмена</button>
          </div>
        </form>
      {/if}
      {#if subjects.length === 0}
        <p class="empty">Предметов пока нет.</p>
      {:else}
        <ul>
          {#each subjects as subject (subject.id)}
            <li>
              <button class="subject" type="button" on:click={() => editSubject(subject)}>
                <i class="dot" style="background:{safeColor(subject.color)}; margin-top:6px"></i>
                <span>
                  <strong>{subject.name}</strong>
                  <small>{subject.teacher}</small>
                </span>
              </button>
            </li>
          {/each}
        </ul>
      {/if}
    </div>

    <div>
      <div class="monthbar">
        <h2 style="margin:0">Задания</h2>
        <button class="btn primary" type="button" on:click={blank} disabled={subjects.length === 0}>Новое</button>
      </div>
      <div class="filters">
        <button type="button" class:on={filter === 'all'} on:click={() => choose('all')}>Все</button>
        <button type="button" class:on={filter === 'soon'} on:click={() => choose('soon')}>Скоро сдать</button>
      </div>

      {#if form}
        <form class="form" on:submit|preventDefault={save}>
          <label class="wide">
            Предмет
            <select bind:value={form.subjectId}>
              {#each subjects as subject}
                <option value={subject.id}>{subject.name}</option>
              {/each}
            </select>
          </label>
          <label class="wide">
            Название
            <input bind:value={form.title} required maxlength="200" autocomplete="off" />
          </label>
          <label class="wide">
            Описание
            <textarea bind:value={form.description} maxlength="4000"></textarea>
          </label>
          <label>
            Срок
            <input type="date" bind:value={form.deadlineDate} required />
          </label>
          <label>
            Время
            <input type="time" bind:value={form.deadlineTime} />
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
            Статус
            <select bind:value={form.status}>
              <option value="open">Открыто</option>
              <option value="in_progress">В работе</option>
              <option value="done">Готово</option>
            </select>
          </label>
          <div class="actions">
            <button class="btn primary" type="submit" disabled={saving}>Сохранить</button>
            {#if form.id}
              <button class="btn danger" type="button" on:click={remove}>Удалить</button>
            {/if}
            <button class="btn quiet" type="button" on:click={() => (form = null)}>Отмена</button>
          </div>
        </form>
      {/if}

      {#if items.length === 0}
        <p class="empty">Заданий нет.</p>
      {:else}
        {#each items as item (item.id)}
          <article class="hw">
            <div class="top">
              <i class="dot" style="background:{safeColor(item.subjectColor)}"></i>
              <span class="muted">{item.subjectName}</span>
            </div>
            <strong>{item.title}</strong>
            {#if item.description}<p class="body">{item.description}</p>{/if}
            <p class="meta" class:overdue={item.overdue}>{deadlineText(item)} · {priorityLabel[item.priority]}</p>
            <div class="tools">
              <select aria-label="Статус" value={item.status} on:change={(e) => setStatus(item, e.currentTarget.value)}>
                {#each Object.entries(statusLabel) as [value, label]}
                  <option {value}>{label}</option>
                {/each}
              </select>
              <button class="btn quiet" type="button" on:click={() => edit(item)}>Изменить</button>
            </div>
          </article>
        {/each}
      {/if}
    </div>
  </div>
</section>
