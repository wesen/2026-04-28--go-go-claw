import { useState } from 'react';
import type { StartRunRequest } from '@/types';
import './StartRunForm.css';

export interface StartRunFormProps {
  onSubmit: (req: StartRunRequest) => void;
  disabled?: boolean;
}

export function StartRunForm({ onSubmit, disabled = false }: StartRunFormProps) {
  const [prompt, setPrompt] = useState('');
  const [inputDb, setInputDb] = useState('');
  const [outputDb, setOutputDb] = useState('');
  const [piMode, setPiMode] = useState('rpc');

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    onSubmit({ prompt, input_db_path: inputDb, output_db_path: outputDb, pi_mode: piMode });
  };

  return (
    <form className="start-run-form" onSubmit={handleSubmit}>
      <div className="start-run-form__field">
        <label className="start-run-form__label">Prompt</label>
        <textarea className="start-run-form__input" rows={3} value={prompt} onChange={(e) => setPrompt(e.target.value)} placeholder="Inspect /data/input.db and summarize what you found." />
      </div>
      <div className="start-run-form__field">
        <label className="start-run-form__label">Input DB path</label>
        <input className="start-run-form__input" value={inputDb} onChange={(e) => setInputDb(e.target.value)} placeholder="tmp/input.db" />
      </div>
      <div className="start-run-form__field">
        <label className="start-run-form__label">Output DB path</label>
        <input className="start-run-form__input" value={outputDb} onChange={(e) => setOutputDb(e.target.value)} placeholder="tmp/output.db" />
      </div>
      <div className="start-run-form__field">
        <label className="start-run-form__label">Pi mode</label>
        <select className="start-run-form__input" value={piMode} onChange={(e) => setPiMode(e.target.value)}>
          <option value="rpc">rpc</option>
          <option value="print">print</option>
        </select>
      </div>
      <button className="start-run-form__submit" type="submit" disabled={disabled || !prompt}>
        Start Run
      </button>
    </form>
  );
}
