import { useId } from 'react'
import {
  Combobox, ComboboxChip, ComboboxChips, ComboboxChipsInput, ComboboxContent,
  ComboboxEmpty, ComboboxItem, ComboboxList, ComboboxTrigger, useComboboxAnchor,
} from '@/components/ui/combobox'

type Props<T> = {
  label: string
  options: T[]
  value: T[]
  format?: (item: T) => string
  onChange: (items: T[]) => void
}

export function FilterCombobox<T extends string | number>({ label, options, value, format = String, onChange }: Props<T>) {
  const id = useId()
  const anchor = useComboboxAnchor()
  return <div className="filter-combobox">
    <label htmlFor={id}>{label}</label>
    <Combobox items={[...new Set([...options, ...value])]} multiple value={value}
      itemToStringLabel={format} itemToStringValue={String} onValueChange={(items, details) => {
        if (details.reason === 'escape-key') {
          details.cancel()
          return
        }
        onChange(items)
      }}>
      <ComboboxChips ref={anchor}>
        {value.map(item => <ComboboxChip key={item}>
          <span className="filter-combobox-chip-label" title={format(item)}>{format(item)}</span>
        </ComboboxChip>)}
        <ComboboxChipsInput id={id} placeholder={value.length ? 'Добавить…' : 'Все варианты'} />
        <ComboboxTrigger aria-label={`Открыть варианты: ${label}`} />
      </ComboboxChips>
      <ComboboxContent anchor={anchor}>
        <ComboboxEmpty>Ничего не найдено</ComboboxEmpty>
        <ComboboxList>{(item: T) => <ComboboxItem key={item} value={item}>{format(item)}</ComboboxItem>}</ComboboxList>
      </ComboboxContent>
    </Combobox>
  </div>
}
