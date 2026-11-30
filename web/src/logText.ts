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

function formatLogLine(line: string): string {
  const bracketed = line.match(/^\[(\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2})\]\s*\[(trace|debug|info|warn|warning|error|fatal|panic)\]\s*(.*)$/i)
  if (bracketed) {
    return `[${bracketed[1]}] [${bracketed[2]!.toLowerCase()}] ${bracketed[3]}`
  }

  const timestamped = line.match(/^(\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2}))\s+(trace|debug|info|warn|warning|error|fatal|panic)\s+(.*)$/i)
  if (!timestamped) return line
  const date = new Date(timestamped[1]!)
  if (!Number.isFinite(date.getTime())) return line
  return `[${logTimestamp.format(date)}] [${timestamped[2]!.toLowerCase()}] ${timestamped[3]}`
}
