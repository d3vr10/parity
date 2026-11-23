import { type ReactNode } from "react";
import { Navigate, Route, Routes } from "react-router-dom";
import { useAuth } from "./AuthContext";
import { SessionProvider, useSession } from "./SessionContext";
import { ChatRealtimeProvider } from "./ChatRealtimeContext";
import { AuthenticatedAppLayout } from "./components/app-layout";
import { RoutePending } from "./components/route-pending";
import { InvitePage } from "./screens/InvitePage";
import { OnboardingPage } from "./screens/OnboardingPage";
import { QueuePage } from "./screens/QueuePage";
import { CallPage } from "./screens/CallPage";
import { SettingsPage } from "./screens/SettingsPage";
import { ChatThreadsPage } from "./screens/ChatThreadsPage";
import { ChatArchivesPage } from "./screens/ChatArchivesPage";
import { ChatThreadPage } from "./screens/ChatThreadPage";
import { UsernameSetupPage } from "./screens/UsernameSetupPage";
import { ContactsPage } from "./screens/ContactsPage";
import { InviteLinkPage } from "./screens/InviteLinkPage";
import { DeviceLinkPage } from "./screens/DeviceLinkPage";
import { QueueLayoutPreview } from "./dev/queue-layout-preview";

function RequireAuth({ children }: { children: ReactNode }) {
  const auth = useAuth();
  if (auth.loading) {
    return <RoutePending variant="list" chrome />;
  }
  if (!auth.accessToken) {
    return <Navigate to="/" replace />;
  }
  return <ChatRealtimeProvider>{children}</ChatRealtimeProvider>;
}

function UsernameGate({ children }: { children: ReactNode }) {
  const session = useSession();
  if (session.profileLoading) {
    return <RoutePending variant="profile" />;
  }
  if (session.needsUsername) {
    return <Navigate to="/username" replace />;
  }
  return children;
}

function ProfileGate({ children }: { children: ReactNode }) {
  const session = useSession();
  if (session.profileLoading) {
    return <RoutePending variant="meet" />;
  }
  if (session.needsProfile) {
    return <Navigate to="/onboarding" replace />;
  }
  return children;
}

/** Logged-in screens that use the design-system shell (nav + theme). */
function AuthedApp({ children }: { children: ReactNode }) {
  return (
    <RequireAuth>
      <AuthenticatedAppLayout>{children}</AuthenticatedAppLayout>
    </RequireAuth>
  );
}

export default function App() {
  return (
    <SessionProvider>
      <Routes>
        <Route path="/" element={<InvitePage />} />
        <Route path="/i/:token" element={<InviteLinkPage />} />
        <Route path="/link" element={<DeviceLinkPage />} />
        <Route
          path="/username"
          element={
            <AuthedApp>
              <UsernameSetupPage />
            </AuthedApp>
          }
        />
        <Route
          path="/onboarding"
          element={
            <AuthedApp>
              <UsernameGate>
                <OnboardingPage />
              </UsernameGate>
            </AuthedApp>
          }
        />
        <Route
          path="/queue"
          element={
            <AuthedApp>
              <UsernameGate>
                <ProfileGate>
                  <QueuePage />
                </ProfileGate>
              </UsernameGate>
            </AuthedApp>
          }
        />
        <Route
          path="/call/:callId"
          element={
            <AuthedApp>
              <UsernameGate>
                <ProfileGate>
                  <CallPage />
                </ProfileGate>
              </UsernameGate>
            </AuthedApp>
          }
        />
        <Route
          path="/contacts"
          element={
            <AuthedApp>
              <UsernameGate>
                <ProfileGate>
                  <ContactsPage />
                </ProfileGate>
              </UsernameGate>
            </AuthedApp>
          }
        />
        <Route
          path="/chat"
          element={
            <AuthedApp>
              <UsernameGate>
                <ProfileGate>
                  <ChatThreadsPage />
                </ProfileGate>
              </UsernameGate>
            </AuthedApp>
          }
        />
        <Route
          path="/chat/archives"
          element={
            <AuthedApp>
              <UsernameGate>
                <ProfileGate>
                  <ChatArchivesPage />
                </ProfileGate>
              </UsernameGate>
            </AuthedApp>
          }
        />
        <Route
          path="/chat/:threadId"
          element={
            <AuthedApp>
              <UsernameGate>
                <ProfileGate>
                  <ChatThreadPage />
                </ProfileGate>
              </UsernameGate>
            </AuthedApp>
          }
        />
        <Route
          path="/settings"
          element={
            <AuthedApp>
              <UsernameGate>
                <ProfileGate>
                  <SettingsPage />
                </ProfileGate>
              </UsernameGate>
            </AuthedApp>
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
    </SessionProvider>
  );
}
