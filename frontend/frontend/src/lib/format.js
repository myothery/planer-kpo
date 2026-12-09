const monthsGen = [
  'января', 'февраля', 'марта', 'апреля', 'мая', 'июня',
  'июля', 'августа', 'сентября', 'октября', 'ноября', 'декабря',
]

const monthsNom = [
  'Январь', 'Февраль', 'Март', 'Апрель', 'Май', 'Июнь',
  'Июль', 'Август', 'Сентябрь', 'Октябрь', 'Ноябрь', 'Декабрь',
]

export const swatches = [
  '#3d6b8a', '#6b5b8a', '#1f6f6a', '#a85a5a',
  '#c47b4a', '#8a7340', '#5a7a62', '#3d5a80',
]

export const priorityLabel = { low: 'низкий', normal: 'обычный', high: 'высокий' }
export const repeatLabel = { none: 'без повтора', daily: 'каждый день', weekly: 'каждую неделю' }
export const statusLabel = { open: 'открыто', in_progress: 'в работе', done: 'готово' }
export const kindLabel = { expense: 'расход', income: 'доход' }

export function cap(s) {
  if (!s) return ''
  return s.charAt(0).toUpperCase() + s.slice(1)
}

export function formatDay(iso, withYear = false) {
  if (!iso) return ''
  const [y, m, d] = iso.split('-').map(Number)
  const base = `${d} ${monthsGen[m - 1]}`
  return withYear ? `${base} ${y}` : base
}

export function formatMonth(ym) {
  if (!ym) return ''
  const [y, m] = ym.split('-').map(Number)
  return `${monthsNom[m - 1]} ${y}`
}

export function formatMoney(n) {
  const v = Number(n) || 0
  const kop = Math.round(Math.abs(v) * 100)
  const formatted = new Intl.NumberFormat('ru-RU', {
    minimumFractionDigits: kop % 100 !== 0 ? 2 : 0,
    maximumFractionDigits: 2,
  }).format(v)
  return `${formatted} ₽`
}

export function signedMoney(kind, n) {
  const body = formatMoney(n)
  return kind === 'income' ? `+${body}` : `−${body}`
}

export function shiftMonth(ym, delta) {
  const [y, m] = ym.split('-').map(Number)
  const d = new Date(y, m - 1 + delta, 1)
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
}

export function parseAmount(raw) {
  const n = Number(String(raw).trim().replace(/\s/g, '').replace(',', '.'))
  if (!Number.isFinite(n) || n <= 0) return null
  return Math.round(n * 100) / 100
}

export function rubInput(n) {
  if (!n) return ''
  const kop = Math.round(Number(n) * 100)
  if (kop % 100 === 0) return String(kop / 100)
  return (kop / 100).toFixed(2)
}

export function safeColor(c) {
  return /^#[0-9a-fA-F]{6}$/.test(c || '') ? c : '#1f6f6a'
}

export function errorText(err) {
  if (!err) return 'Что-то пошло не так'
  if (typeof err === 'string') return err
  if (err.message) return String(err.message)
  return String(err)
}

export function deadlineText(item) {
  const time = item.deadlineTime ? `, ${item.deadlineTime}` : ''
  const day = formatDay(item.deadlineDate)
  if (item.overdue) return `просрочено · ${day}${time}`
  return `до ${day}${time}`
}
