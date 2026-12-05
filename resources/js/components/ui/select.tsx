import { Select as SelectPrimitive } from '@base-ui/react/select';
import Icon from '../Icon';

const Select = SelectPrimitive.Root;

function SelectValue(props: SelectPrimitive.Value.Props) {
    return <SelectPrimitive.Value data-slot="select-value" {...props} />;
}

function SelectTrigger({ children, ...props }: SelectPrimitive.Trigger.Props) {
    return (
        <SelectPrimitive.Trigger data-slot="select-trigger" className="select-trigger" {...props}>
            {children}
            <SelectPrimitive.Icon className="select-arrow">
                <Icon name="chevron" />
            </SelectPrimitive.Icon>
        </SelectPrimitive.Trigger>
    );
}

function SelectContent({ children, ...props }: SelectPrimitive.Popup.Props) {
    return (
        <SelectPrimitive.Portal>
            <SelectPrimitive.Positioner
                side="bottom"
                sideOffset={4}
                align="start"
                alignItemWithTrigger={false}
                className="select-positioner"
            >
                <SelectPrimitive.Popup data-slot="select-content" className="select-content" {...props}>
                    <SelectPrimitive.ScrollUpArrow className="select-scroll-arrow select-scroll-up">
                        <Icon name="chevron" />
                    </SelectPrimitive.ScrollUpArrow>
                    <SelectPrimitive.List>{children}</SelectPrimitive.List>
                    <SelectPrimitive.ScrollDownArrow className="select-scroll-arrow select-scroll-down">
                        <Icon name="chevron" />
                    </SelectPrimitive.ScrollDownArrow>
                </SelectPrimitive.Popup>
            </SelectPrimitive.Positioner>
        </SelectPrimitive.Portal>
    );
}

function SelectItem({ children, ...props }: SelectPrimitive.Item.Props) {
    return (
        <SelectPrimitive.Item data-slot="select-item" className="select-item" {...props}>
            <SelectPrimitive.ItemText>{children}</SelectPrimitive.ItemText>
            <SelectPrimitive.ItemIndicator className="select-check">
                <Icon name="check" />
            </SelectPrimitive.ItemIndicator>
        </SelectPrimitive.Item>
    );
}

export { Select, SelectContent, SelectItem, SelectTrigger, SelectValue };
