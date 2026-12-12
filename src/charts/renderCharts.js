import { fmt } from '../analytics.js'

export function graph(series, opts = {}) {
  let W = opts.w || 840,
    H = opts.h || 220,
    L = 55,
    R = W - 20,
    T = 14,
    B = H - 32,
    all = series.flat(),
    min = opts.lo ?? Math.floor(Math.min(...all)),
    max = opts.hi ?? Math.ceil(Math.max(...all))
  if (max === min) max = min + 1
  let y = (v) => B - ((v - min) / (max - min)) * (B - T),
    x = (i, n) => L + ((R - L) * i) / Math.max(1, n - 1),
    body = ''
  for (let i = 0; i <= 4; i++) {
    let v = min + ((max - min) * i) / 4
    body +=
      '<path d="M' +
      L +
      ' ' +
      y(v) +
      'H' +
      R +
      '" stroke="#393833"/><text x="' +
      (L - 8) +
      '" y="' +
      (y(v) + 4) +
      '" text-anchor="end">' +
      fmt(v, opts.dec || 0) +
      (opts.unit || '') +
      '</text>'
  }
  if (min < 0 && max > 0)
    body += '<path d="M' + L + ' ' + y(0) + 'H' + R + '" stroke="#736e63"/>'
  series.forEach((s, j) => {
    let pts = s
      .map((v, i) => x(i, s.length).toFixed(2) + ',' + y(v).toFixed(2))
      .join(' ')
    if (series.length === 1)
      body +=
        '<polygon points="' +
        pts +
        ' ' +
        R +
        ',' +
        y(Math.max(min, 0)) +
        ' ' +
        L +
        ',' +
        y(Math.max(min, 0)) +
        '" fill="#eab66c" opacity=".055"/>'
    body +=
      '<polyline points="' +
      pts +
      '" fill="none" stroke="' +
      (series.length === 1 ? '#f0ba72' : '#d6a86e') +
      '" opacity="' +
      (series.length === 1 ? 1 : 0.32) +
      '" stroke-width="' +
      (series.length === 1 ? 2.5 : 1.3) +
      '"/>'
  })
  let ticks = opts.ticks || ['1', '25', '50', '75', '100']
  ticks.forEach(
    (v, i) =>
      (body +=
        '<text x="' +
        x(i, ticks.length) +
        '" y="' +
        (H - 7) +
        '" text-anchor="' +
        (i === 0 ? 'start' : i === ticks.length - 1 ? 'end' : 'middle') +
        '">' +
        v +
        '</text>'),
  )
  return svg(W, H, body, opts.title || 'График')
}
function svg(w, h, b, title) {
  return (
    '<svg class="chart" role="img" aria-label="' +
    title +
    '" viewBox="0 0 ' +
    w +
    ' ' +
    h +
    '">' +
    b +
    '</svg>'
  )
}
export function histogram(data, w = 820, h = 198) {
  let lo = Math.floor(Math.min(...data) / 10) * 10,
    hi = Math.ceil(Math.max(...data) / 10) * 10
  if (lo === hi) hi = lo + 10
  let bins = Array(10).fill(0)
  data.forEach(
    (v) => bins[Math.min(9, Math.floor(((v - lo) / (hi - lo)) * 10))]++,
  )
  let peak = Math.max(...bins),
    bottom = h - 35,
    left = 38,
    bw = (w - left - 14) / 10,
    body = ''
  for (let i = 0; i <= 2; i++) {
    let n = Math.round((peak * i) / 2),
      y = bottom - (n / peak) * (bottom - 15)
    body +=
      '<path d="M38 ' +
      y +
      'H' +
      (w - 14) +
      '" stroke="#393833"/><text x="30" y="' +
      (y + 4) +
      '" text-anchor="end">' +
      n +
      '</text>'
  }
  bins.forEach((v, i) => {
    let hh = (v / peak) * (bottom - 15)
    body +=
      '<rect x="' +
      (left + i * bw + 2) +
      '" y="' +
      (bottom - hh) +
      '" width="' +
      (bw - 4) +
      '" height="' +
      hh +
      '" rx="2" fill="' +
      (lo + ((i + 0.5) * (hi - lo)) / 10 < 0 ? '#9a8474' : '#d2aa73') +
      '"/>'
  })
  for (let i of [0, 5, 10])
    body +=
      '<text x="' +
      (left + i * bw) +
      '" y="' +
      (h - 8) +
      '" text-anchor="' +
      (i === 0 ? 'start' : i === 10 ? 'end' : 'middle') +
      '">' +
      fmt(lo + (i * (hi - lo)) / 10) +
      ' $</text>'
  return svg(w, h, body, 'Гистограмма распределения')
}
export function finalBalanceChart(values) {
  const dollars = values.map(Math.round)
  const low = Math.min(...dollars),
    high = Math.max(...dollars)
  const step = Math.max(1, Math.ceil((high - low + 1) / 8))
  const counts = Array(Math.floor((high - low) / step) + 1).fill(0)
  dollars.forEach((v) => counts[Math.floor((v - low) / step)]++)
  const peak = Math.max(...counts),
    left = 120,
    width = 145
  let marks = ''
  counts.forEach((count, i) => {
    const y = 12 + (counts.length - 1 - i) * 24
    const from = low + i * step,
      to = Math.min(high, from + step - 1)
    const label = from === to ? fmt(from) : fmt(from) + '–' + fmt(to)
    const length = (width * count) / peak
    marks +=
      '<text x="110" y="' +
      (y + 12) +
      '" text-anchor="end">' +
      label +
      '</text>'
    marks +=
      '<rect x="' +
      left +
      '" y="' +
      y +
      '" width="' +
      length +
      '" height="15" rx="2" fill="#d2aa73"/>'
    marks +=
      '<text x="' +
      (left + length + 6) +
      '" y="' +
      (y + 12) +
      '">' +
      count +
      '</text>'
  })
  return svg(
    304,
    218,
    marks,
    'Распределение итогового баланса в USD по вертикали. Длина полосы показывает число симуляций.',
  )
}
