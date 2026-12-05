import { Combobox as ComboboxPrimitive } from '@base-ui/react/combobox';
import Icon from '../Icon';

const Combobox = ComboboxPrimitive.Root;
const ComboboxValue = ComboboxPrimitive.Value;
const ComboboxList = ComboboxPrimitive.List;
const ComboboxEmpty = ComboboxPrimitive.Empty;

function ComboboxTrigger({ children, ...props }: ComboboxPrimitive.Trigger.Props) {
    return (
        <ComboboxPrimitive.Trigger data-slot="combobox-trigger" className="select-trigger" {...props}>
            <span data-slot="select-value">{children}</span>
            <ComboboxPrimitive.Icon className="select-arrow">
                <Icon name="chevron" />
            </ComboboxPrimitive.Icon>
        </ComboboxPrimitive.Trigger>
    );
}

function ComboboxContent(props: ComboboxPrimitive.Popup.Props) {
    return (
        <ComboboxPrimitive.Portal>
            <ComboboxPrimitive.Positioner side="bottom" sideOffset={4} align="start" className="select-positioner">
                <ComboboxPrimitive.Popup
                    data-slot="combobox-content"
                    className="select-content combobox-content"
                    {...props}
                />
            </ComboboxPrimitive.Positioner>
        </ComboboxPrimitive.Portal>
    );
}

function ComboboxInput(props: ComboboxPrimitive.Input.Props) {
    return <ComboboxPrimitive.Input data-slot="combobox-input" className="combobox-input" {...props} />;
}

function ComboboxItem({ children, ...props }: ComboboxPrimitive.Item.Props) {
    return (
        <ComboboxPrimitive.Item data-slot="combobox-item" className="select-item" {...props}>
            {children}
            <ComboboxPrimitive.ItemIndicator className="select-check">
                <Icon name="check" />
            </ComboboxPrimitive.ItemIndicator>
        </ComboboxPrimitive.Item>
    );
}

export {
    Combobox,
    ComboboxContent,
    ComboboxEmpty,
    ComboboxInput,
    ComboboxItem,
    ComboboxList,
    ComboboxTrigger,
    ComboboxValue,
};
