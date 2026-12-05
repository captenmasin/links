import { Form } from '@inertiajs/react';
import { useState } from 'react';
import FormErrors from './FormErrors';

export type AIConfiguration = { enabled: boolean; has_key: boolean; model: string };

export default function AISettings({ ai }: { ai: AIConfiguration }) {
    const [showKey, setShowKey] = useState(false);
    return (
        <section className="settings-section" aria-labelledby="ai-heading">
            <h2 id="ai-heading">AI organisation</h2>
            <div className="settings-section-body">
                <div className="settings-row settings-import">
                    <h3>Auto-categorise and tag items</h3>
                    <p id="ai-sharing" className="settings-description">
                        Use your own OpenAI API key for new items. Titles, link URLs without query strings, notes,
                        descriptions and an excerpt of saved article text are sent to OpenAI. Uploads use their filename
                        and notes; file contents are not sent. Existing labels are kept. OpenAI API charges apply.
                    </p>
                    <Form
                        action="/settings/ai"
                        method="patch"
                        aria-labelledby="ai-heading"
                        aria-describedby="ai-sharing"
                        disableWhileProcessing
                        resetOnSuccess={['api_key']}
                        onError={(errors) => {
                            document.getElementById(errors.api_key ? 'ai-api-key' : 'ai-model')?.focus();
                        }}
                        transform={(data) => ({ ...data, enabled: data.enabled === '1' })}
                    >
                        {({ errors, processing }) => (
                            <>
                                <label className="checkbox-label">
                                    <input type="checkbox" name="enabled" value="1" defaultChecked={ai.enabled} />
                                    Automatically organise new items
                                </label>
                                <label htmlFor="ai-api-key">OpenAI API key</label>
                                <input
                                    id="ai-api-key"
                                    name="api_key"
                                    type={showKey ? 'text' : 'password'}
                                    autoComplete="new-password"
                                    autoCapitalize="none"
                                    autoCorrect="off"
                                    spellCheck={false}
                                    maxLength={512}
                                    aria-invalid={!!errors.api_key}
                                    aria-describedby="ai-key-hint ai-errors"
                                />
                                <button
                                    type="button"
                                    className="settings-text-action"
                                    aria-pressed={showKey}
                                    aria-controls="ai-api-key"
                                    onClick={() => setShowKey(!showKey)}
                                >
                                    {showKey ? 'Hide key' : 'Show key'}
                                </button>
                                <p id="ai-key-hint" className="field-hint">
                                    {ai.has_key
                                        ? 'A key is saved. Leave blank to keep it, or enter a replacement.'
                                        : 'Your key is encrypted and is never returned to the browser.'}
                                </p>
                                <label htmlFor="ai-model">OpenAI model</label>
                                <input
                                    id="ai-model"
                                    name="model"
                                    type="text"
                                    defaultValue={ai.model}
                                    required
                                    maxLength={100}
                                    pattern="[a-zA-Z0-9._:\-]+"
                                    autoCapitalize="none"
                                    autoCorrect="off"
                                    spellCheck={false}
                                    aria-invalid={!!errors.model}
                                    aria-describedby="ai-model-hint ai-errors"
                                />
                                <p id="ai-model-hint" className="field-hint">
                                    Choose a model available to your key that supports structured outputs.
                                </p>
                                <div id="ai-errors">
                                    <FormErrors errors={errors} />
                                </div>
                                <button type="submit" className="button primary">
                                    {processing ? 'Saving…' : 'Save AI settings'}
                                </button>
                            </>
                        )}
                    </Form>
                </div>
                {ai.has_key && (
                    <div className="settings-row">
                        <p className="settings-description">Removing your key also turns off automatic organisation.</p>
                        <Form action="/settings/ai" method="delete" disableWhileProcessing>
                            <button type="submit" className="button secondary">
                                Remove API key
                            </button>
                        </Form>
                    </div>
                )}
            </div>
        </section>
    );
}
