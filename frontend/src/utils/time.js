/**
 * Converts SRT timestamp "HH:MM:SS,mmm" to seconds (float).
 * @param {string} srtTime
 * @returns {number}
 */
export function srtTimeToSeconds(srtTime) {
  const [time, ms] = srtTime.split(',')
  const [h, m, s] = time.split(':').map(Number)
  return h * 3600 + m * 60 + s + Number(ms) / 1000
}

/**
 * Formats a total-seconds number to a display string.
 * Returns "HH:MM:SS" when hours > 0, otherwise "MM:SS".
 * @param {number} totalSeconds
 * @returns {string}
 */
export function secondsToDisplay(totalSeconds) {
  const h = Math.floor(totalSeconds / 3600)
  const m = Math.floor((totalSeconds % 3600) / 60)
  const s = Math.floor(totalSeconds % 60)
  if (h > 0) {
    return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
  }
  return `${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
}
