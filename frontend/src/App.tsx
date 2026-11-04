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

function RequireAuth({ children }: { children: ReactNode }) {
  const auth = useAuth();
  if (auth.loading) {
    return (
      <div className="flex min-h-dvh items-center justify-center bg-background text-muted">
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

function ProfileGate({ children }: { children: ReactNode }) {
  const session = useSession();
  if (session.profileLoading) {
    return (
      <div className="flex min-h-dvh items-center justify-center bg-background text-muted">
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
        path="/onboarding"
        element={
          <RequireAuth>
            <OnboardingPage />
          </RequireAuth>
        }
      />
      <Route
        path="/queue"
        element={
          <RequireAuth>
            <ProfileGate>
              <QueuePage />
            </ProfileGate>
          </RequireAuth>
        }
      />
      <Route
        path="/call/:callId"
        element={
          <RequireAuth>
            <ProfileGate>
              <CallPage />
            </ProfileGate>
          </RequireAuth>
        }
      />
      <Route
        path="/chat"
        element={
          <RequireAuth>
            <ProfileGate>
              <ChatThreadsPage />
            </ProfileGate>
          </RequireAuth>
        }
      />
      <Route
        path="/chat/:threadId"
        element={
          <RequireAuth>
            <ProfileGate>
              <ChatThreadPage />
            </ProfileGate>
          </RequireAuth>
        }
      />
      <Route
        path="/settings"
        element={
          <RequireAuth>
            <ProfileGate>
              <SettingsPage />
            </ProfileGate>
          </RequireAuth>
        }
      />
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  );
}
