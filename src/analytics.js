export function fmt(value, digits = 2) {
  return Number.isFinite(value)
    ? value.toLocaleString('ru-RU', { maximumFractionDigits: digits })
    : '-'
}
export const amount = (value, unit) =>
  Number.isFinite(value) ? fmt(value) + ' ' + unit : '-'
export const stamp = (value) =>
  value
    ? new Date(value).toLocaleString('ru-RU', {
        dateStyle: 'short',
        timeStyle: 'short',
      })
    : '-'
export function duration(seconds) {
  if (seconds == null) return '-'
  return (
    Math.floor(seconds / 86400) +
    ' д ' +
    Math.floor((seconds % 86400) / 3600) +
    ' ч ' +
    Math.floor((seconds % 3600) / 60) +
    ' мин ' +
    (seconds % 60) +
    ' с'
  )
}
