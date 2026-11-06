import { type ReactNode } from "react";
import { Navigate, Route, Routes } from "react-router-dom";
import { useAuth } from "./AuthContext";
import { SessionProvider, useSession } from "./SessionContext";
import { ChatRealtimeProvider } from "./ChatRealtimeContext";
import { InvitePage } from "./screens/InvitePage";
import { OnboardingPage } from "./screens/OnboardingPage";
import { QueuePage } from "./screens/QueuePage";
import { CallPage } from "./screens/CallPage";
import { SettingsPage } from "./screens/SettingsPage";
import { ChatThreadsPage } from "./screens/ChatThreadsPage";
import { ChatThreadPage } from "./screens/ChatThreadPage";
import { UsernameSetupPage } from "./screens/UsernameSetupPage";
import { ContactsPage } from "./screens/ContactsPage";
import { QueueLayoutPreview } from "./dev/queue-layout-preview";

function RequireAuth({ children }: { children: ReactNode }) {
  const auth = useAuth();
  if (auth.loading) {
    return (
      <div className="flex min-h-dvh items-center justify-center bg-background text-muted-foreground">
        Restoring session…
      </div>
    );
  }
  if (!auth.accessToken) {
    return <Navigate to="/" replace />;
  }
  return (
    <SessionProvider>
      <ChatRealtimeProvider>{children}</ChatRealtimeProvider>
    </SessionProvider>
  );
}

function UsernameGate({ children }: { children: ReactNode }) {
  const session = useSession();
  if (session.profileLoading) {
    return (
      <div className="flex min-h-dvh items-center justify-center bg-background text-muted-foreground">
        Loading…
      </div>
    );
  }
  if (session.needsUsername) {
    return <Navigate to="/username" replace />;
  }
  return children;
}

function ProfileGate({ children }: { children: ReactNode }) {
  const session = useSession();
  if (session.profileLoading) {
    return (
      <div className="flex min-h-dvh items-center justify-center bg-background text-muted-foreground">
        Loading…
      </div>
    );
  }
  if (session.needsProfile) {
    return <Navigate to="/onboarding" replace />;
  }
  return children;
}

export default function App() {
  return (
    <Routes>
      <Route path="/" element={<InvitePage />} />
      <Route
        path="/username"
        element={
          <RequireAuth>
            <UsernameSetupPage />
          </RequireAuth>
        }
      />
      <Route
        path="/onboarding"
        element={
          <RequireAuth>
            <UsernameGate>
              <OnboardingPage />
            </UsernameGate>
          </RequireAuth>
        }
      />
      <Route
        path="/queue"
        element={
          <RequireAuth>
            <UsernameGate>
              <ProfileGate>
                <QueuePage />
              </ProfileGate>
            </UsernameGate>
          </RequireAuth>
        }
      />
      <Route
        path="/call/:callId"
        element={
          <RequireAuth>
            <UsernameGate>
              <ProfileGate>
                <CallPage />
              </ProfileGate>
            </UsernameGate>
          </RequireAuth>
        }
      />
      <Route
        path="/contacts"
        element={
          <RequireAuth>
            <UsernameGate>
              <ProfileGate>
                <ContactsPage />
              </ProfileGate>
            </UsernameGate>
          </RequireAuth>
        }
      />
      <Route
        path="/chat"
        element={
          <RequireAuth>
            <UsernameGate>
              <ProfileGate>
                <ChatThreadsPage />
              </ProfileGate>
            </UsernameGate>
          </RequireAuth>
        }
      />
      <Route
        path="/chat/:threadId"
        element={
          <RequireAuth>
            <UsernameGate>
              <ProfileGate>
                <ChatThreadPage />
              </ProfileGate>
            </UsernameGate>
          </RequireAuth>
        }
      />
      <Route
        path="/settings"
        element={
          <RequireAuth>
            <UsernameGate>
              <ProfileGate>
                <SettingsPage />
              </ProfileGate>
            </UsernameGate>
          </RequireAuth>
        }
      />
      {import.meta.env.DEV ? (
        <>
          <Route path="/__dev/queue-idle" element={<QueueLayoutPreview mode="idle" />} />
          <Route path="/__dev/queue-search" element={<QueueLayoutPreview mode="search" />} />
        </>
      ) : null}
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}
