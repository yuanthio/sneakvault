import { AdminDashboard, AdminGuard } from "@/features/admin";

export default function AdminPage() {
  return (
    <AdminGuard>
      <AdminDashboard />
    </AdminGuard>
  );
}
