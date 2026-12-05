export type LabelOptions = { categories: { value: string; label: string }[]; tags: string[] };
export const splitTags = (value: string) =>
    value
        .split(',')
        .map((tag) => tag.trim())
        .filter(Boolean);

type Props = {
    prefix: string;
    category?: string;
    tags?: string;
    categories?: LabelOptions['categories'];
    disabled?: boolean;
    onChange?: (field: 'category' | 'tags', value: string) => void;
    onInput?: () => void;
};

export default function OrganisationFields({
    prefix,
    category = '',
    tags = '',
    categories = [],
    disabled,
    onChange,
    onInput,
}: Props) {
    return (
        <div className="organisation-fields" onInput={onInput}>
            <label htmlFor={`${prefix}-category`}>
                Category <span className="optional">(optional)</span>
            </label>
            <input
                id={`${prefix}-category`}
                name="category"
                type="text"
                list={`${prefix}-categories`}
                maxLength={80}
                disabled={disabled}
                {...(onChange
                    ? { value: category, onChange: (event) => onChange('category', event.target.value) }
                    : { defaultValue: category })}
            />
            <datalist id={`${prefix}-categories`}>
                {categories.map((option) => (
                    <option key={option.value} value={option.label} />
                ))}
            </datalist>
            <label htmlFor={`${prefix}-tags`}>
                Tags <span className="optional">(optional)</span>
            </label>
            <input
                id={`${prefix}-tags`}
                name="tags"
                type="text"
                maxLength={840}
                disabled={disabled}
                aria-describedby={`${prefix}-tags-hint`}
                autoCapitalize="none"
                autoCorrect="off"
                spellCheck={false}
                {...(onChange
                    ? { value: tags, onChange: (event) => onChange('tags', event.target.value) }
                    : { defaultValue: tags })}
            />
            <p id={`${prefix}-tags-hint`} className="field-hint">
                Separate tags with commas. Up to 20 tags.
            </p>
        </div>
    );
}
