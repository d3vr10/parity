import { lazy, Suspense } from "react";
import { Navigate, Route, Routes } from "react-router-dom";
import { SessionProvider } from "./SessionContext";
import { RoutePending } from "./components/route-pending";
import {
  AppChromeLayout,
  ProfileGateLayout,
  RequireAuthLayout,
  UsernameGateLayout,
} from "./components/AuthedShell";
import { InvitePage } from "./screens/InvitePage";
import { OnboardingPage } from "./screens/OnboardingPage";
const QueuePage = lazy(() => import("./screens/QueuePage").then((m) => ({ default: m.QueuePage })));
const CallPage = lazy(() => import("./screens/CallPage").then((m) => ({ default: m.CallPage })));
const SettingsPage = lazy(() => import("./screens/SettingsPage").then((m) => ({ default: m.SettingsPage })));
const CrewLayout = lazy(() => import("./screens/CrewLayout").then((m) => ({ default: m.CrewLayout })));
import { UsernameSetupPage } from "./screens/UsernameSetupPage";
import { InviteLinkPage } from "./screens/InviteLinkPage";
import { DeviceLinkPage } from "./screens/DeviceLinkPage";
import { QueueLayoutPreview } from "./dev/queue-layout-preview";

export default function App() {
  return (
    <SessionProvider>
      <Routes>
        <Route path="/" element={<InvitePage />} />
        <Route path="/i/:token" element={<InviteLinkPage />} />
        <Route path="/link" element={<DeviceLinkPage />} />

        <Route element={<RequireAuthLayout />}>
          <Route element={<AppChromeLayout />}>
            <Route path="/username" element={<UsernameSetupPage />} />

            <Route element={<UsernameGateLayout />}>
              <Route path="/onboarding" element={<OnboardingPage />} />

              <Route element={<ProfileGateLayout />}>
                <Route
                  path="/queue"
                  element={
                    <Suspense fallback={<RoutePending variant="meet" />}>
                      <QueuePage />
                    </Suspense>
                  }
                />
                <Route
                  path="/call/:callId"
                  element={
                    <Suspense fallback={<RoutePending variant="call" />}>
                      <CallPage />
                    </Suspense>
                  }
                />
                <Route path="/contacts" element={<Navigate to="/chat/contacts" replace />} />
                <Route
                  path="/chat"
                  element={
                    <Suspense fallback={<RoutePending variant="list" />}>
                      <CrewLayout />
                    </Suspense>
                  }
                >
                  <Route index />
                  <Route path="archives" />
                  <Route path="contacts" />
                  <Route path=":threadId" />
                </Route>
                <Route
                  path="/settings"
                  element={
                    <Suspense fallback={<RoutePending variant="profile" />}>
                      <SettingsPage />
                    </Suspense>
                  }
                />
              </Route>
            </Route>
          </Route>
        </Route>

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