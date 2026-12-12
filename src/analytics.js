export const curve = [
  0, -0.23, -1.21, -0.83, -1.7, -1.03, -1.31, -0.77, -0.5, -1.34, -1.06, -2.45,
  -2.5, -1.83, -0.66, 0.35, 1.1, 1.85, 1.29, 2.47, 2.4, 2.22, 2.03, 1.34, 1.4,
  1.54, 3.01, 2.92, 3.8, 4.25, 4.21, 5.26, 5.2, 5.29, 4.25, 4.34, 3.9, 4.18,
  5.4, 5.09, 6.1, 5.64, 5.94, 5.72, 5.5, 6.22, 5.7, 6.91, 6.8, 6.31, 5.54, 4.62,
  4.2, 3.6, 4.34, 3.4, 3.6, 4.39, 4.94, 6.29, 6.7, 7.55, 7.14, 8.1, 8.3, 7.88,
  8.21, 7.18, 7.4, 7.63, 8.82, 9.17, 9.8, 9.88, 8.86, 9.51, 8.8, 9.36, 9.4,
  9.63, 10.1, 9.47, 10.16, 9.1, 9.3, 8.92, 8.58, 8.71, 8.1, 9.11, 8.79, 10.03,
  10.3, 10.47, 11.14, 10.72, 11.4, 10.78, 11.29, 10.68, 10.6, 11.67, 11.79,
  13.46, 13.8, 13.84, 13.11, 12.92, 12.7, 12.46, 13.46, 12.72, 13.3, 12.91,
  12.81, 12.85, 12.4,
]
export const fmt = (n, digits = 0) =>
  n.toLocaleString('ru-RU', {
    minimumFractionDigits: digits,
    maximumFractionDigits: digits,
  })
function rng(seed) {
  return () => (seed = (seed * 1664525 + 1013904223) >>> 0) / 4294967296
}
export function trades(f) {
  let a = Array.from({ length: 100 }, (_, i) =>
    i < 60 ? 21 + (i % 10) * 7.2 : -(18 + (i % 8) * 8.6),
  )
  for (let start of [0, 60]) {
    let end = start === 0 ? 60 : 100,
      target = start === 0 ? 3240 : -2000,
      sum = a.slice(start, end).reduce((x, y) => x + y, 0)
    for (let i = start; i < end; i++) a[i] *= (target / sum) * f
  }
  let rand = rng(43)
  for (let j = 99; j > 0; j--) {
    let k = Math.floor(rand() * (j + 1))
    ;[a[j], a[k]] = [a[k], a[j]]
  }
  return a
}
export function monte(a, method) {
  let random = rng(89),
    lines = [],
    final = [],
    worst = 0,
    ruin = 0
  for (let i = 0; i < 100; i++) {
    let bag = [...a],
      v = 10000,
      top = v,
      low = v,
      line = [v]
    for (let j = 0; j < a.length; j++) {
      let delta =
        method === 'bootstrap'
          ? a[Math.floor(random() * a.length)]
          : bag.splice(Math.floor(random() * bag.length), 1)[0]
      v += delta
      top = Math.max(top, v)
      low = Math.min(low, v)
      worst = Math.max(worst, ((top - v) / top) * 100)
      line.push(v)
    }
    if (low <= 5000) ruin++
    if (i < 15) lines.push(line)
    final.push(v)
  }
  return {
    lines,
    final,
    worst,
    ruin,
    median: [...final].sort((a, b) => a - b)[50],
  }
}
export function strategyRatios(curve, factor) {
  // Four chart intervals separate successive daily observations.
  const balances = curve
    .filter((_, i) => i % 4 === 0)
    .map((v) => 1 + (v * factor) / 100)
  const returns = balances
    .slice(1)
    .map((balance, i) => balance / balances[i] - 1)
  const count = returns.length
  if (count < 2) return ['—', '—']
  const mean = returns.reduce((sum, v) => sum + v, 0) / count
  const variance =
    returns.reduce((sum, v) => sum + (v - mean) ** 2, 0) / (count - 1)
  const downsideVariance =
    returns.reduce((sum, v) => sum + Math.min(v, 0) ** 2, 0) / count
  return [variance, downsideVariance].map((v) =>
    v > 0 ? fmt(mean / Math.sqrt(v), 2) : '—',
  )
}
