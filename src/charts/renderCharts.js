import { fmt } from '../analytics.js'

export function graph(series, opts = {}) {
  let W = opts.w || 840,
    H = opts.h || 220,
    L = 55,
    R = W - 20,
    T = 14,
    B = H - 32,
    all = series.flat(),
    min = opts.lo ?? Math.floor(all.reduce((a, b) => Math.min(a, b), Infinity)),
    max = opts.hi ?? Math.ceil(all.reduce((a, b) => Math.max(a, b), -Infinity))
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
