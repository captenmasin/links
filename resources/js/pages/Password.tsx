import { Form, Link } from '@inertiajs/react';
import FormErrors from '../components/FormErrors';
export default function Password({
    reset,
    expired,
    token,
    email,
}: {
    reset: boolean;
    expired?: boolean;
    token?: string;
    email?: string;
}) {
    return (
        <div className="auth-shell">
            <Link className="brand" href="/">
                <img src="/icon.svg?v=15" width="28" height="28" alt="" />
                stash
            </Link>
            <div className="auth-card">
                <h1>{expired ? 'Reset link expired' : 'Reset password'}</h1>
                {expired ? (
                    <>
                        <p className="dialog-description">Request a new link to reset your password.</p>
                        <Link className="button primary" href="/forgot-password">
                            Request reset link
                        </Link>
                    </>
                ) : (
                    <Form
                        action={reset ? '/reset-password' : '/forgot-password'}
                        method="post"
                        disableWhileProcessing
                        resetOnSuccess={['password', 'password_confirmation']}
                    >
                        {({ errors }) => (
                            <>
                                <FormErrors errors={errors} />
                                {reset && <input type="hidden" name="token" value={token} />}
                                <label htmlFor="email">Email</label>
                                <input
                                    id="email"
                                    name="email"
                                    type="email"
                                    autoComplete={reset ? 'username' : 'email'}
                                    autoCapitalize="none"
                                    autoCorrect="off"
                                    spellCheck={false}
                                    required
                                    maxLength={255}
                                    defaultValue={email}
                                    readOnly={reset}
                                    autoFocus={!reset}
                                />
                                {reset && (
                                    <>
                                        <label htmlFor="password">New password</label>
                                        <input
                                            id="password"
                                            name="password"
                                            type="password"
                                            autoComplete="new-password"
                                            required
                                            minLength={10}
                                            maxLength={255}
                                            aria-describedby="password-hint"
                                            autoFocus
                                        />
                                        <p id="password-hint" className="field-hint">
                                            At least 10 characters.
                                        </p>
                                        <label htmlFor="password_confirmation">Confirm password</label>
                                        <input
                                            id="password_confirmation"
                                            name="password_confirmation"
                                            type="password"
                                            autoComplete="new-password"
                                            required
                                            minLength={10}
                                            maxLength={255}
                                        />
                                    </>
                                )}
                                <button className="button primary full-width">
                                    {reset ? 'Reset password' : 'Send reset link'}
                                </button>
                            </>
                        )}
                    </Form>
                )}
                <p className="auth-switch">
                    <Link href="/login">Back to sign in</Link>
                </p>
            </div>
        </div>
    );
}
