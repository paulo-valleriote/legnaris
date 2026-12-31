import { useState, type FormEvent } from 'react';
import { useMutation } from '@tanstack/react-query';
import { failureCopy } from '../api/error_mapper';
import type { FeedbackInput } from '../api/client';
import { useApiClient } from '../app/providers';
import { message, messageWith } from '../l10n/strings';
import { originPage } from '../shell/origin_page';
import { Button } from '../ui/button';
import { Field } from '../ui/field';
import { Notice } from '../ui/notice';
import { RadioCards, type RadioCardOption } from '../ui/radio_cards';
import { browserName } from './browser_name';
import './feedback.css';

export const FEEDBACK_MAX_LENGTH = 2000;

type Category = FeedbackInput['category'];

const PROMPTS = {
  bug: 'feedback.bugPrompt',
  idea: 'feedback.ideaPrompt',
  question: 'feedback.questionPrompt',
} as const;

const CATEGORIES: readonly Category[] = ['bug', 'idea', 'question'];

export function FeedbackScreen() {
  const client = useApiClient();
  const [category, setCategory] = useState<Category>('bug');
  const [text, setText] = useState('');
  const [page] = useState(originPage);
  const browser = browserName(window.navigator.userAgent);

  const send = useMutation({
    mutationFn: (input: FeedbackInput) => client.sendFeedback(input),
    onSuccess: () => setText(''),
    networkMode: 'always',
  });

  const options: readonly RadioCardOption<Category>[] = CATEGORIES.map((value) => ({
    value,
    title: message(`feedback.${value}`),
    description: message(`feedback.${value}Description`),
  }));

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (text.trim() === '' || send.isPending) {
      return;
    }
    send.mutate({ category, message: text, page, appVersion: __APP_BUILD__ });
  };

  const edit = (value: string) => {
    setText(value);
    if (send.isSuccess || send.isError) {
      send.reset();
    }
  };

  return (
    <form className="lg-feedback" onSubmit={submit}>
      <div className="lg-feedback__choice">
        <h2 className="lg-feedback__title">{message('feedback.title')}</h2>
        <RadioCards
          label={message('feedback.typeLabel')}
          value={category}
          options={options}
          onChange={setCategory}
        />
      </div>
      <div className="lg-feedback__panel">
        <h3 className="lg-feedback__prompt">{message(PROMPTS[category])}</h3>
        <Field
          label={message('feedback.messageLabel')}
          multiline
          rows={8}
          maxLength={FEEDBACK_MAX_LENGTH}
          placeholder={message('feedback.placeholder')}
          hint={messageWith('feedback.count', { count: text.length, max: FEEDBACK_MAX_LENGTH })}
          value={text}
          readOnly={send.isPending}
          onChange={edit}
        />
        <div className="lg-feedback__context">
          <p className="lg-feedback__context-label">{message('feedback.contextLabel')}</p>
          <ul className="lg-feedback__chips">
            {page === '' ? null : <li>{messageWith('feedback.contextPage', { page })}</li>}
            <li>{messageWith('feedback.contextVersion', { version: __APP_BUILD__ })}</li>
            {browser === '' ? null : <li>{browser}</li>}
          </ul>
        </div>
        {send.isSuccess ? (
          <Notice tone="success" live="polite">
            {message('feedback.sent')}
          </Notice>
        ) : null}
        {send.isError ? (
          <Notice tone="danger" live="polite">
            {messageWith('feedback.failed', { reason: failureCopy(send.error) })}
          </Notice>
        ) : null}
        <Button
          type="submit"
          className="lg-feedback__send"
          loading={send.isPending}
          disabled={text.trim() === ''}
        >
          {message('feedback.send')}
        </Button>
      </div>
    </form>
  );
}
