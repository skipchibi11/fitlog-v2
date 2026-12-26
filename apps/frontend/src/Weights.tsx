import { useEffect, useState, type SubmitEvent } from 'react';
import { messageOf } from './api';
import { toLocalDateTime } from './date';
import { listWeights, recordWeight, type WeightRecord } from './weight';

const dateFormat = new Intl.DateTimeFormat('ja-JP', { dateStyle: 'medium', timeStyle: 'short' });

export function Weights() {
  const [records, setRecords] = useState<WeightRecord[]>();
  const [listError, setListError] = useState('');
  const [version, setVersion] = useState(0);

  useEffect(() => {
    let active = true;
    listWeights().then(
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
      <h2>体重を記録</h2>
      <WeightForm onRecorded={() => setVersion((v) => v + 1)} />
      <h2>体重の履歴（最新30件）</h2>
      {listError && <p role="alert">{listError}</p>}
      {!records && !listError && <p>読み込み中…</p>}
      {records?.length === 0 && <p>まだ記録がありません。</p>}
      {records && records.length > 0 && (
        <ul aria-label="体重の履歴">
          {records.map((record) => (
            <li key={record.id}>
              <time dateTime={record.measuredAt}>{dateFormat.format(new Date(record.measuredAt))}</time>
              <strong>{record.weightKg.toFixed(1)} kg</strong>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

function WeightForm({ onRecorded }: { onRecorded: () => void }) {
  const [weight, setWeight] = useState('');
  const [measuredAt, setMeasuredAt] = useState(() => toLocalDateTime(new Date()));
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState('');

  async function submit(event: SubmitEvent<HTMLFormElement>) {
    event.preventDefault();
    setSubmitting(true);
    setError('');
    try {
      await recordWeight(Number(weight), new Date(measuredAt));
      setWeight('');
      setMeasuredAt(toLocalDateTime(new Date()));
      onRecorded();
    } catch (e) {
      setError(messageOf(e));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <form onSubmit={(event) => void submit(event)}>
      <label>
        体重（kg）
        <input
          type="number"
          inputMode="decimal"
          min="20"
          max="300"
          step="0.1"
          required
          value={weight}
          onChange={(event) => setWeight(event.target.value)}
        />
      </label>
      <label>
        測定日時
        <input
          type="datetime-local"
          required
          value={measuredAt}
          onChange={(event) => setMeasuredAt(event.target.value)}
        />
      </label>
      <button disabled={submitting}>{submitting ? '記録中…' : '記録する'}</button>
      {error && <p role="alert">{error}</p>}
    </form>
  );
}
