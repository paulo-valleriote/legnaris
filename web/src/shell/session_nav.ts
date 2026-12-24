import { useId, useState, useSyncExternalStore } from 'react';
import { useAccountUsername } from '../account/account_queries';
import { useAuthSession } from '../app/providers';

export interface SessionNav {
  readonly authenticated: boolean;
  readonly username: string | null;
  readonly signingOut: boolean;
  readonly signOutFailed: boolean;
  readonly signOutFailureId: string;
  readonly signOut: () => void;
}

export function useSessionNav(): SessionNav {
  const session = useAuthSession();
  const snapshot = useSyncExternalStore(session.subscribe, session.getSnapshot);
  const [signingOut, setSigningOut] = useState(false);
  const [signOutFailed, setSignOutFailed] = useState(false);
  const signOutFailureId = useId();
  const authenticated = snapshot.state === 'authenticated';
  const username = useAccountUsername(authenticated);

  const signOut = () => {
    if (signingOut) {
      return;
    }
    setSigningOut(true);
    setSignOutFailed(false);
    void session
      .logout()
      .catch(() => setSignOutFailed(true))
      .finally(() => setSigningOut(false));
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
