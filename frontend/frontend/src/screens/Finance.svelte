<script>
  import { onMount } from 'svelte'
  import {
    ListCategories, SaveCategory, DeleteCategory,
    ListTransactions, SaveTransaction, DeleteTransaction,
    SaveBudget, MonthSummary,
  } from '../lib/api'
  import {
    formatMonth, formatMoney, signedMoney, shiftMonth, parseAmount, rubInput,
    safeColor, kindLabel, formatDay, errorText,
  } from '../lib/format'

  export let today

  let month = today.slice(0, 7)
  let categories = []
  let summary = { income: 0, expense: 0, balance: 0, lines: [] }
  let transactions = []
  let form = { id: '', categoryId: '', amount: '', occurredOn: today, note: '' }
  let catName = ''
  let catKind = 'expense'
  let error = ''
  let saving = false

  $: warnings = (summary.lines || []).filter((line) => line.warn)
  $: expenses = (summary.lines || []).filter((line) => line.kind === 'expense')
  $: incomes = (summary.lines || []).filter((line) => line.kind === 'income')

  async function reload() {
    try {
      const [cats, sum, txs] = await Promise.all([
        ListCategories(),
        MonthSummary(month),
        ListTransactions(month),
      ])
      categories = cats
      summary = sum
      transactions = txs
      if (!form.categoryId) {
        form.categoryId = cats.find((c) => c.kind === 'expense')?.id || cats[0]?.id || ''
      }
      error = ''
    } catch (e) {
      error = errorText(e)
    }
  }

  onMount(reload)

  async function move(delta) {
    month = shiftMonth(month, delta)
    form = { ...form, id: '', amount: '', note: '', occurredOn: today.startsWith(month) ? today : `${month}-01` }
    await reload()
  }

  function editTx(tx) {
    form = {
      id: tx.id,
      categoryId: tx.categoryId,
      amount: rubInput(tx.amount),
      occurredOn: tx.occurredOn,
      note: tx.note,
    }
  }

  function resetForm() {
    const categoryId = form.categoryId
    form = {
      id: '',
      categoryId,
      amount: '',
      occurredOn: today.startsWith(month) ? today : `${month}-01`,
      note: '',
    }
  }

  async function saveTx() {
    const amount = parseAmount(form.amount)
    if (amount == null) {
      error = 'Сумма должна быть больше нуля'
      return
    }
    if (!form.categoryId) {
      error = 'Выберите категорию'
      return
    }
    saving = true
    try {
      const saved = await SaveTransaction({
        id: form.id,
        categoryId: form.categoryId,
        amount,
        occurredOn: form.occurredOn,
        note: form.note,
      })
      month = saved.occurredOn.slice(0, 7)
      form = { id: '', categoryId: form.categoryId, amount: '', occurredOn: saved.occurredOn, note: '' }
      await reload()
    } catch (e) {
      error = errorText(e)
    } finally {
      saving = false
    }
  }

  async function removeTx(id) {
    if (!id) return
    try {
      await DeleteTransaction(id)
      if (form.id === id) resetForm()
      await reload()
    } catch (e) {
      error = errorText(e)
    }
  }

  async function onLimit(line, event) {
    const raw = event.currentTarget.value.trim()
    let limit = 0
    if (raw) {
      const n = Number(raw.replace(/\s/g, '').replace(',', '.'))
      if (!Number.isFinite(n) || n < 0) {
        error = 'Лимит — это сумма в рублях'
        return
      }
      limit = n
    }
    try {
      await SaveBudget({ categoryId: line.categoryId, month, limit })
      await reload()
    } catch (e) {
      error = errorText(e)
    }
  }

  async function addCategory() {
    saving = true
    try {
      const created = await SaveCategory({ name: catName, kind: catKind })
      catName = ''
      form.categoryId = created.id
      await reload()
    } catch (e) {
      error = errorText(e)
    } finally {
      saving = false
    }
  }

  async function removeCategory(id) {
    if (!id) return
    try {
      await DeleteCategory(id)
      if (form.categoryId === id) form.categoryId = ''
      await reload()
    } catch (e) {
      error = errorText(e)
    }
  }
</script>

<section class="page">
  <div class="monthbar">
    <button class="iconbtn" type="button" aria-label="Предыдущий месяц" on:click={() => move(-1)}>‹</button>
    <h1>{formatMonth(month)}</h1>
    <button class="iconbtn" type="button" aria-label="Следующий месяц" on:click={() => move(1)}>›</button>
  </div>
  {#if error}<p class="error" role="alert">{error}</p>{/if}

  <dl class="totals">
    <div><dt>Доходы</dt><dd>{formatMoney(summary.income)}</dd></div>
    <div><dt>Расходы</dt><dd>{formatMoney(summary.expense)}</dd></div>
    <div><dt>Остаток</dt><dd>{formatMoney(summary.balance)}</dd></div>
  </dl>

  {#if warnings.length}
    <div class="banner">
      {#each warnings as line}
        <p>
          {line.name}: {line.over ? 'лимит превышен' : 'достигнуто 80% лимита'}.
        </p>
      {/each}
    </div>
  {/if}

  <h2>{form.id ? 'Операция' : 'Новая операция'}</h2>
  <form class="op" on:submit|preventDefault={saveTx}>
    <label>
      Сумма, ₽
      <input bind:value={form.amount} inputmode="decimal" placeholder="350" autocomplete="off" required />
    </label>
    <label class="grow">
      Категория
      <select bind:value={form.categoryId}>
        {#each categories as category}
          <option value={category.id}>{category.name} · {kindLabel[category.kind]}</option>
        {/each}
      </select>
    </label>
    <label>
      Дата
      <input type="date" bind:value={form.occurredOn} required />
    </label>
    <label class="grow">
      Заметка
      <input bind:value={form.note} maxlength="500" autocomplete="off" />
    </label>
    <button class="btn primary" type="submit" disabled={saving}>{form.id ? 'Сохранить' : 'Добавить'}</button>
    {#if form.id}
      <button class="btn quiet" type="button" on:click={resetForm}>Отмена</button>
    {/if}
  </form>

  <h2>По категориям</h2>
  {#if expenses.length === 0 && incomes.length === 0}
    <p class="empty">В этом месяце операций пока нет.</p>
  {/if}
  {#if expenses.length}
    <ul>
      {#each expenses as line (line.categoryId)}
        <li class="sum">
          <span class="name">
            <i class="dot" style="background:{safeColor(line.color)}"></i>
            {line.name}
          </span>
          <span class="amt">{formatMoney(line.amount)}</span>
          <div class="limitbox">
            <div class="bar" class:warn={line.warn}><span style="width:{line.bar}%"></span></div>
            <label>
              Лимит, ₽
              <input
                value={rubInput(line.limit)}
                inputmode="decimal"
                placeholder="нет"
                on:change={(e) => onLimit(line, e)}
              />
            </label>
          </div>
          {#if line.over}
            <p class="warn" style="grid-column: 1 / -1">Лимит превышен</p>
          {:else if line.warn}
            <p class="warn" style="grid-column: 1 / -1">Достигнуто 80% лимита</p>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
  {#if incomes.length}
    <h2>Доходы</h2>
    <ul>
      {#each incomes as line (line.categoryId)}
        <li class="sum">
          <span class="name">
            <i class="dot" style="background:{safeColor(line.color)}"></i>
            {line.name}
          </span>
          <span class="amt plus">{formatMoney(line.amount)}</span>
        </li>
      {/each}
    </ul>
  {/if}

  <h2>Операции</h2>
  {#if transactions.length === 0}
    <p class="empty">За этот месяц записей нет.</p>
  {:else}
    <ul>
      {#each transactions as tx (tx.id)}
        <li class="tx">
          <span class="time">{formatDay(tx.occurredOn)}</span>
          <button class="btn quiet" style="text-align:left; padding-left:0" type="button" on:click={() => editTx(tx)}>
            <span class="title">{tx.categoryName}</span>
            {#if tx.note}<span class="muted" style="display:block">{tx.note}</span>{/if}
          </button>
          <span class="amt" class:plus={tx.kind === 'income'}>{signedMoney(tx.kind, tx.amount)}</span>
          <button class="btn quiet" type="button" on:click={() => removeTx(tx.id)}>Удалить</button>
        </li>
      {/each}
    </ul>
  {/if}

  <h2>Категории</h2>
  <form class="op" on:submit|preventDefault={addCategory}>
    <label class="grow">
      Название
      <input bind:value={catName} required maxlength="200" autocomplete="off" />
    </label>
    <label>
      Тип
      <select bind:value={catKind}>
        <option value="expense">Расход</option>
        <option value="income">Доход</option>
      </select>
    </label>
    <button class="btn" type="submit" disabled={saving}>Добавить</button>
  </form>
  <ul>
    {#each categories as category (category.id)}
      <li class="sum">
        <span class="name">
          <i class="dot" style="background:{safeColor(category.color)}"></i>
          {category.name}
          <span class="muted">{kindLabel[category.kind]}</span>
        </span>
        <button class="btn quiet" type="button" on:click={() => removeCategory(category.id)}>Удалить</button>
      </li>
    {/each}
  </ul>
</section>
