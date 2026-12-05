// Logs are displayed as plain text, so terminal formatting must be removed.
export function formatLogText(value: string): string {
  return value
    // OSC sequences include terminal titles and hyperlink wrappers.
    .replace(/(?:\u001b\]|\u009d)[\s\S]*?(?:\u0007|\u001b\\|\u009c)/g, '')
    .replace(/(?:\u001b\[|\u009b)[0-?]*[ -/]*[@-~]/g, '')
    .split('\n')
    .map(formatLogLine)
    .join('\n')
}

const logTimestamp = new Intl.DateTimeFormat('sv-SE', {
  timeZone: 'Asia/Shanghai',
  year: 'numeric', month: '2-digit', day: '2-digit',
  hour: '2-digit', minute: '2-digit', second: '2-digit', hourCycle: 'h23',
})

const syslogMonths: Record<string, string> = {
  Jan: '01', Feb: '02', Mar: '03', Apr: '04', May: '05', Jun: '06',
  Jul: '07', Aug: '08', Sep: '09', Oct: '10', Nov: '11', Dec: '12',
}

function normalizeLogLevel(level: string): string {
  const lowered = level.trim().toLowerCase()
  return lowered === 'warning' ? 'warn' : lowered
}

function inferLogLevel(message: string): string {
  if (/\b(error|failed|fatal|panic)\b/i.test(message)) return 'error'
  if (/\b(warn|warning|rejected|timeout)\b/i.test(message)) return 'warn'
  return 'info'
}

function normalizeLogMessage(message: string): string {
  return message.replace(/\t+/g, ' ').trim()
}

function formatLogLine(line: string): string {
  const bracketed = line.match(/^\[(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2})\]\s*\[(trace|debug|info|warn|warning|error|fatal|panic)\]\s*(.*)$/i)
  if (bracketed) {
    return `[${bracketed[1]}] [${normalizeLogLevel(bracketed[2]!)}] ${normalizeLogMessage(bracketed[3]!)}`
  }

  const timestamped = line.match(/^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2}))\s+(trace|debug|info|warn|warning|error|fatal|panic)\s+(.*)$/i)
  if (timestamped) {
    const date = new Date(timestamped[1]!)
    if (!Number.isFinite(date.getTime())) return line
    return `[${logTimestamp.format(date)}] [${normalizeLogLevel(timestamped[2]!)}] ${normalizeLogMessage(timestamped[3]!)}`
  }

  // Strip optional journalctl prefix and normalize Xray inner timestamp: YYYY/MM/DD HH:mm:ss(.usec)
  const xrayCandidate = line.replace(
    /^(?:[A-Z][a-z]{2}\s+\d{1,2}\s+\d{2}:\d{2}:\d{2}|\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:?\d{2}))\s+\S+\s+\S+?:\s+/,
    '',
  )
  const xrayMatch = xrayCandidate.match(/^(\d{4})\/(\d{2})\/(\d{2})\s+(\d{2}:\d{2}:\d{2})(?:\.\d+)?\s+(.*)$/)
  if (xrayMatch) {
    const ts = `${xrayMatch[1]}-${xrayMatch[2]}-${xrayMatch[3]} ${xrayMatch[4]}`
    let rest = xrayMatch[5]!.trim()
    let level = ''
    const innerLevel = rest.match(/^\[(trace|debug|info|warn|warning|error|fatal|panic)\]\s*(.*)$/i)
    if (innerLevel) {
      level = normalizeLogLevel(innerLevel[1]!)
      rest = innerLevel[2]!.trim()
    } else {
      level = inferLogLevel(rest)
    }
    return `[${ts}] [${level}] ${normalizeLogMessage(rest)}`
  }

  // Fallback for plain journalctl syslog lines without an inner timestamp.
  const syslog = line.match(/^([A-Z][a-z]{2})\s+(\d{1,2})\s+(\d{2}:\d{2}:\d{2})\s+\S+\s+([^:]+):\s*(.*)$/)
  if (syslog) {
    const month = syslogMonths[syslog[1]!]
    if (month) {
      const year = new Date().getFullYear()
      const day = syslog[2]!.padStart(2, '0')
      const msg = `${syslog[4]}: ${syslog[5]}`
      return `[${year}-${month}-${day} ${syslog[3]}] [${inferLogLevel(msg)}] ${normalizeLogMessage(msg)}`
    }
  }

  return line
}
