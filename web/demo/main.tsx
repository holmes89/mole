import { useRef } from 'react'
import { createRoot } from 'react-dom/client'
import { MoleRepl, type MoleReplHandle } from '../src/index.js'
import '@xterm/xterm/css/xterm.css'
import '../src/styles/index.css'

// Run `npm run sync-wasm` first: it builds mole.wasm into web/public/.
const wasmUrl = new URL('../public/mole.wasm', import.meta.url).href
const wasmExecUrl = new URL('../public/wasm_exec.js', import.meta.url).href

function Demo() {
  const repl = useRef<MoleReplHandle>(null)
  return (
    <div>
      <div style={{ display: 'flex', gap: '0.5rem', marginBottom: '0.75rem' }}>
        <button onClick={() => void repl.current?.reset()}>Reset</button>
      </div>
      <div className="box">
        <MoleRepl ref={repl} wasmUrl={wasmUrl} wasmExecUrl={wasmExecUrl} />
      </div>
    </div>
  )
}

createRoot(document.getElementById('root')!).render(<Demo />)
