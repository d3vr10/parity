import { Navigate, Outlet } from "react-router-dom";
import { useAuth } from "../AuthContext";
import { ChatRealtimeProvider } from "../ChatRealtimeContext";
import { AuthenticatedAppLayout } from "./app-layout";
import { RoutePending } from "./route-pending";
import { useSession } from "../SessionContext";

export function RequireAuthLayout() {
  const auth = useAuth();
  if (auth.loading) {
    return <RoutePending variant="list" chrome />;
  }
  if (!auth.accessToken) {
    return <Navigate to="/" replace />;
  }
  return (
    <ChatRealtimeProvider>
      <Outlet />
    </ChatRealtimeProvider>
  );
}

export function AppChromeLayout() {
  return (
    <AuthenticatedAppLayout>
      <Outlet />
    </AuthenticatedAppLayout>
  );
}

export function UsernameGateLayout() {
  const session = useSession();
  if (session.profileLoading && !session.profile) {
    return <RoutePending variant="profile" />;
  }
  if (session.needsUsername) {
    return <Navigate to="/username" replace />;
  }
  return <Outlet />;
}

export function ProfileGateLayout() {
  const session = useSession();
  if (session.profileLoading && !session.profile) {
    return <RoutePending variant="meet" />;
  }
  if (session.needsProfile) {
    return <Navigate to="/onboarding" replace />;
  }
  return <Outlet />;
}
