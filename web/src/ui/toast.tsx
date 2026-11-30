import { message } from '../l10n/strings';
import { CloseIcon } from './icons';

export interface ToastProps {
  message: string;
  variant?: 'info' | 'success' | 'warning' | 'danger';
  onDismiss?: () => void;
}

export function Toast({ message: msg, variant = 'info', onDismiss }: ToastProps) {
  if (!msg || msg.trim() === '') return null;
  return (
    <div className={`lg-toast lg-toast--${variant}`} role="status">
      <span className="lg-toast__message">{msg}</span>
      {onDismiss ? (
        <button
          type="button"
          className="lg-toast__dismiss"
          onClick={onDismiss}
          aria-label={message('ui.dismiss')}
        >
          <CloseIcon />
        </button>
      ) : null}
    </div>
  );
}
