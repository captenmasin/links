export default function FormErrors({ errors }: { errors: Record<string, string | string[]> }) {
    const messages = Object.values(errors).flat();
    return messages.length ? (
        <div className="form-errors" role="alert">
            {messages.map((message, n) => (
                <p key={n}>{message}</p>
            ))}
        </div>
    ) : null;
}
