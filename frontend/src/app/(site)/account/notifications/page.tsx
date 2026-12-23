import { AuthGuard } from "@/features/auth";
import { NotificationsPanel } from "@/features/notification";

export default function NotificationsPage() {
  return (
    <AuthGuard>
      <main className="mx-auto w-full max-w-3xl px-6 py-12 sm:px-10">
        <NotificationsPanel />
      </main>
    </AuthGuard>
  );
}
