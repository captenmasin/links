import BrandLogo from '../components/BrandLogo';
import { Form, Link } from '@inertiajs/react';
import FormErrors from '../components/FormErrors';
import Icon from '../components/Icon';
export default function Auth({ register }: { register: boolean }) {
    return (
        <div className="auth-shell">
            <header className="auth-header">
                <Link className="brand" href="/">
                    <BrandLogo />
                </Link>
                <Link className="auth-alternate" href={register ? '/login' : '/register'}>
                    {register ? 'Sign in' : 'Create account'} <Icon name="arrow" />
                </Link>
            </header>
            <div className="auth-card">
                <h1 id="auth-title">{register ? 'Create account' : 'Sign in'}</h1>
                <Form
                    action={register ? '/register' : '/login'}
                    method="post"
                    aria-labelledby="auth-title"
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
                                autoCapitalize="none"
                                autoCorrect="off"
                                spellCheck={false}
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
                                aria-describedby={register ? 'password-hint' : undefined}
                            />
                            {register ? (
                                <>
                                    <p id="password-hint" className="field-hint">
                                        Use at least 10 characters.
                                    </p>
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
                                <div className="auth-options">
                                    <label className="checkbox-label">
                                        <input type="checkbox" name="remember" value="1" defaultChecked />
                                        Keep me signed in
                                    </label>
                                    <p className="forgot-link">
                                        <Link href="/forgot-password">Forgot password?</Link>
                                    </p>
                                </div>
                            )}
                            <button className="button primary full-width auth-submit">
                                {register ? 'Create account' : 'Sign in'}
                                <Icon name="arrow" />
                            </button>
                        </>
                    )}
                </Form>
            </div>
        </div>
    );
}
