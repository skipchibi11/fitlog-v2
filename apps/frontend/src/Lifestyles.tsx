import { useEffect, useState, type SubmitEvent } from 'react';
import { messageOf } from './api';
import { toLocalDate } from './date';
import {
  describe,
  fields,
  findLifestyle,
  listLifestyles,
  saveLifestyle,
  type Lifestyle,
  type LifestyleRecord,
} from './lifestyle';

export function Lifestyles() {
  const [date, setDate] = useState(() => toLocalDate(new Date()));
  const [records, setRecords] = useState<LifestyleRecord[]>();
  const [listError, setListError] = useState('');
  const [version, setVersion] = useState(0);

  useEffect(() => {
    let active = true;
    listLifestyles().then(
      (items) => {
        if (!active) return;
        setRecords(items);
        setListError('');
      },
      (error: unknown) => {
        if (active) setListError(messageOf(error));
      },
    );
    return () => {
      active = false;
    };
  }, [version]);

  return (
    <section>
      <h2>生活習慣を記録</h2>
      <label>
        日付
        <input
          type="date"
          max={toLocalDate(new Date())}
          value={date}
          onChange={(event) => {
            if (event.target.value) setDate(event.target.value);
          }}
        />
      </label>
      {/* 日付ごとに状態を分け、別の日の選択が残らないようにする */}
      <LifestyleForm key={date} date={date} onSaved={() => setVersion((v) => v + 1)} />
      <h2>生活習慣の履歴（最新30日分）</h2>
      {listError && <p role="alert">{listError}</p>}
      {!records && !listError && <p>読み込み中…</p>}
      {records?.length === 0 && <p>まだ記録がありません。</p>}
      {records && records.length > 0 && (
        <ul aria-label="生活習慣の履歴">
          {records.map((record) => (
            <li key={record.date}>
              <time dateTime={record.date}>{record.date.replaceAll('-', '/')}</time>
              <span>{describe(record)}</span>
              <button type="button" aria-label={`${record.date}を修正`} onClick={() => setDate(record.date)}>
                修正
              </button>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

function LifestyleForm({ date, onSaved }: { date: string; onSaved: () => void }) {
  const [values, setValues] = useState<Partial<Lifestyle>>({});
  // 登録済みの内容を確認できるまで保存させず、気づかない上書きを防ぐ
  const [status, setStatus] = useState<'loading' | 'failed' | 'ready' | 'saving'>('loading');
  const [exists, setExists] = useState(false);
  const [saved, setSaved] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    let active = true;
    findLifestyle(date).then(
      (record) => {
        if (!active) return;
        if (record) {
          setValues(Object.fromEntries(fields.map(({ key }) => [key, record[key]])));
          setExists(true);
        }
        setStatus('ready');
      },
      (e: unknown) => {
        if (!active) return;
        setError(messageOf(e));
        setStatus('failed');
      },
    );
    return () => {
      active = false;
    };
  }, [date]);

  async function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    setStatus('saving');
    setError('');
    setSaved(false);
    try {
      await saveLifestyle(date, values);
      setExists(true);
      setSaved(true);
      onSaved();
    } catch (e) {
      setError(messageOf(e));
    } finally {
      setStatus('ready');
    }
  }

  return (
    <form onSubmit={(event) => void submit(event)}>
      {fields.map(({ key, label, options }) => (
        <fieldset key={key} disabled={status !== 'ready'}>
          <legend>{label}</legend>
          {Object.entries(options).map(([value, text]) => (
            <label key={value} className="option">
              <input
                type="radio"
                name={key}
                value={value}
                required
                checked={values[key] === value}
                onChange={() => {
                  setValues((current) => ({ ...current, [key]: value }));
                  setSaved(false);
                }}
              />
              {text}
            </label>
          ))}
        </fieldset>
      ))}
      <button disabled={status !== 'ready'}>{exists ? '修正を保存' : '生活習慣を保存'}</button>
      {saved && <p role="status">保存しました。</p>}
      {error && <p role="alert">{error}</p>}
    </form>
  );
}
