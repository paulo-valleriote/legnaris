import { useId, useState, useSyncExternalStore } from 'react';
import { useAccountUsername } from '../account/account_queries';
import { useAuthSession } from '../app/providers';
import { requestLeave } from './leave_guard';

export interface SessionNav {
  readonly authenticated: boolean;
  readonly username: string | null;
  readonly signingOut: boolean;
  readonly signOutFailed: boolean;
  readonly signOutFailureId: string;
  readonly signOut: (onFailed: () => void) => void;
}

export function useSessionNav(): SessionNav {
  const session = useAuthSession();
  const snapshot = useSyncExternalStore(session.subscribe, session.getSnapshot);
  const [signingOut, setSigningOut] = useState(false);
  const [signOutFailed, setSignOutFailed] = useState(false);
  const signOutFailureId = useId();
  const authenticated = snapshot.state === 'authenticated';
  const username = useAccountUsername(authenticated);

  const signOut = (onFailed: () => void) => {
    if (signingOut) {
      return;
    }
    requestLeave(() => {
      setSigningOut(true);
      setSignOutFailed(false);
      void session
        .logout()
        .catch(() => {
          setSignOutFailed(true);
          onFailed();
        })
        .finally(() => setSigningOut(false));
    });
  };

  return {
    authenticated,
    username,
    signingOut,
    signOutFailed,
    signOutFailureId,
    signOut,
  };
}
