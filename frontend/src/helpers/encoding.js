export function base64_url_encode(input) {
  const bytes = new TextEncoder().encode(String(input ?? ''))
  let binary = ''
  for (const byte of bytes) {
    binary += String.fromCharCode(byte)
  }
  let output = btoa(binary)
  output = output.replaceAll('+', '.')
  output = output.replaceAll('/', '_')
  output = output.replaceAll('=', '-')
  return output
}