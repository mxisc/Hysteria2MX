// Logs are displayed as plain text, so terminal formatting must be removed.
export function formatLogText(value: string): string {
  return value
    // OSC sequences include terminal titles and hyperlink wrappers.
    .replace(/(?:\u001b\]|\u009d)[\s\S]*?(?:\u0007|\u001b\\|\u009c)/g, '')
    // CSI sequences include colors, cursor movement, and line clearing.
    .replace(/(?:\u001b\[|\u009b)[0-?]*[ -/]*[@-~]/g, '')
    .replace(/\u001b[ -/]*[@-Z\\-_]/g, '')
}
