import { useRef, type ComponentProps, type PointerEvent } from 'react';

function outside(event: PointerEvent<HTMLDialogElement>) {
    const bounds = event.currentTarget.getBoundingClientRect();
    return (
        event.clientX < bounds.left ||
        event.clientX > bounds.right ||
        event.clientY < bounds.top ||
        event.clientY > bounds.bottom
    );
}

export default function Dialog(props: ComponentProps<'dialog'>) {
    const backdropPointer = useRef<number | null>(null);
    return (
        <dialog
            {...props}
            closedby="any"
            onPointerDown={(event) => {
                props.onPointerDown?.(event);
                if ('closedBy' in HTMLDialogElement.prototype) return;
                backdropPointer.current =
                    !event.defaultPrevented &&
                    event.button === 0 &&
                    event.target === event.currentTarget &&
                    outside(event)
                        ? event.pointerId
                        : null;
            }}
            onPointerUp={(event) => {
                props.onPointerUp?.(event);
                if ('closedBy' in HTMLDialogElement.prototype) return;
                const dismiss =
                    backdropPointer.current === event.pointerId &&
                    event.target === event.currentTarget &&
                    outside(event);
                backdropPointer.current = null;
                if (dismiss && !event.defaultPrevented) event.currentTarget.close();
            }}
            onPointerCancel={(event) => {
                backdropPointer.current = null;
                props.onPointerCancel?.(event);
            }}
        />
    );
}
