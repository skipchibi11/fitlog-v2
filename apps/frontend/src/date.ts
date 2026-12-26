const pad = (n: number) => String(n).padStart(2, '0');

/** 端末のタイムゾーンでの YYYY-MM-DD */
export const toLocalDate = (date: Date) =>
  `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;

/** datetime-local の値（端末のタイムゾーンでの YYYY-MM-DDTHH:mm） */
export const toLocalDateTime = (date: Date) =>
  `${toLocalDate(date)}T${pad(date.getHours())}:${pad(date.getMinutes())}`;
