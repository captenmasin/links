import { Link } from '@inertiajs/react';
export default function Error({ error }: { error: { status: number; message: string } }) {
    return (
        <>
            <h1>{error.status}</h1>
            <p>{error.message}</p>
            <Link className="back-link" href="/">
                Back to saved items
            </Link>
        </>
    );
}
