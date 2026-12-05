import { Form, Link } from '@inertiajs/react';
import FormErrors from '../components/FormErrors';
import Icon from '../components/Icon';
export default function Auth({ register }: { register: boolean }) {
    return (
        <div className="auth-shell">
            <Link className="brand" href="/">
                <img src="/icon.svg?v=15" width="34" height="38" alt="" />
                stash
            </Link>
            <div className="auth-card">
                <div className="auth-bookmark">
                    <Icon name="library" />
                </div>
                <h1>{register ? 'Create account' : 'Sign in'}</h1>
                <Form
                    action={register ? '/register' : '/login'}
                    method="post"
                    resetOnSuccess={['password', 'password_confirmation']}
                    disableWhileProcessing
                >
                    {({ errors }) => (
                        <>
                            <FormErrors errors={errors} />
                            {register && (
                                <>
                                    <label htmlFor="name">Name</label>
                                    <input
                                        id="name"
                                        name="name"
                                        autoComplete="name"
                                        required
                                        maxLength={100}
                                        autoFocus
                                    />
                                </>
                            )}
                            <label htmlFor="email">Email</label>
                            <input
                                type="email"
                                id="email"
                                name="email"
                                autoComplete="email"
                                required
                                maxLength={255}
                                autoFocus={!register}
                            />
                            <label htmlFor="password">Password</label>
                            <input
                                type="password"
                                id="password"
                                name="password"
                                autoComplete={register ? 'new-password' : 'current-password'}
                                required
                                minLength={register ? 10 : undefined}
                                maxLength={255}
                            />
                            {register ? (
                                <>
                                    <p className="field-hint">Use at least 10 characters.</p>
                                    <label htmlFor="password_confirmation">Confirm password</label>
                                    <input
                                        type="password"
                                        id="password_confirmation"
                                        name="password_confirmation"
                                        autoComplete="new-password"
                                        required
                                        minLength={10}
                                        maxLength={255}
                                    />
                                </>
                            ) : (
                                <>
                                    <label className="checkbox-label">
                                        <input type="checkbox" name="remember" value="1" />
                                        Keep me signed in
                                    </label>
                                    <p className="forgot-link">
                                        <Link href="/forgot-password">Forgot password?</Link>
                                    </p>
                                </>
                            )}
                            <button className="button primary full-width auth-submit">
                                {register ? 'Create account' : 'Sign in'}
                                <Icon name="arrow" />
                            </button>
                        </>
                    )}
                </Form>
                <p className="auth-switch">
                    {register ? (
                        <>
                            Already have an account? <Link href="/login">Sign in</Link>
                        </>
                    ) : (
                        <>
                            New to Stash? <Link href="/register">Create an account</Link>
                        </>
                    )}
                </p>
            </div>
        </div>
    );
}
