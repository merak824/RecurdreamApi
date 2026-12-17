export type CacheTier = keyof typeof cacheThemes

export const cacheTier = (hitRate: number): CacheTier => {
  if (hitRate >= 90) return 'super'
  if (hitRate >= 70) return 'great'
  if (hitRate >= 40) return 'good'
  if (hitRate > 0) return 'low'
  return 'none'
}

export const cacheThemes = {
  none: {
    text: 'text-gray-600 dark:text-gray-400', badge: '', bar: '',
  },
  low: {
    text: 'text-rose-700 dark:text-rose-400',
    badge: 'bg-rose-100 dark:bg-rose-400/15',
    bar: 'from-rose-600 to-rose-400',
    flame: { rim: '#db123a', tip: '#ff2147', middle: '#ff4742', base: '#ff805d', core: '#ffd1a8' },
  },
  good: {
    text: 'text-sky-700 dark:text-sky-300',
    badge: 'bg-sky-100 dark:bg-sky-400/15',
    bar: 'from-sky-600 to-cyan-400',
    flame: { rim: '#1167ed', tip: '#008aff', middle: '#00caff', base: '#52f4ff', core: '#d6ffff' },
  },
  great: {
    text: 'text-violet-700 dark:text-violet-300',
    badge: 'bg-violet-100 dark:bg-violet-400/15',
    bar: 'from-violet-600 to-fuchsia-400',
    flame: { rim: '#7525ed', tip: '#9a36ff', middle: '#c962ff', base: '#ed98ff', core: '#fff0ff' },
  },
  super: {
    text: 'text-amber-700 dark:text-amber-300',
    badge: 'bg-amber-100 dark:bg-amber-400/15',
    bar: 'from-orange-500 to-amber-300',
    flame: { rim: '#ff7100', tip: '#ff9d00', middle: '#ffce0a', base: '#ffed57', core: '#fffddd' },
  },
}
