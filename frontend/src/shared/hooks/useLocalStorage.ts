import { useEffect, useState, type Dispatch, type SetStateAction } from 'react';

export function useLocalStorage<T>(
  key: string,
  defaultValue: T,
  deserialize?: (raw: string) => T,
  serialize: (val: T) => string = String,
): [T, Dispatch<SetStateAction<T>>] {
  const [value, setValue] = useState<T>(() => {
    if (typeof window === 'undefined') return defaultValue;
    const saved = window.localStorage.getItem(key);
    if (saved === null) return defaultValue;
    return deserialize ? deserialize(saved) : (saved as unknown as T);
  });

  useEffect(() => {
    window.localStorage.setItem(key, serialize(value));
  }, [key, value, serialize]);

  return [value, setValue];
}
