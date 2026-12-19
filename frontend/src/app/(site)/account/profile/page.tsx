import { AuthGuard, ProfilePanel } from "@/features/auth";

export default function ProfilePage() {
  return (
    <AuthGuard>
      <ProfilePanel />
    </AuthGuard>
  );
}
